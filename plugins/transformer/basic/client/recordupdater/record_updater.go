package recordupdater

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/cloudquery/plugins/transformer/basic/client/schemaupdater"
	"github.com/cloudquery/cloudquery/plugins/transformer/basic/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/cloudquery/plugin-sdk/v4/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// RecordUpdater takes an `arrow.RecordBatch` and knows how to make simple subsequent changes to it.
// It doesn't know which table it belongs to or if the changes make sense.
type RecordUpdater struct {
	record        arrow.RecordBatch
	schemaUpdater *schemaupdater.SchemaUpdater
}

func New(record arrow.RecordBatch) *RecordUpdater {
	return &RecordUpdater{
		record:        record,
		schemaUpdater: schemaupdater.New(record.Schema()),
	}
}

const redactedByCQMessage = "Redacted by CloudQuery |"
const redactedByCQMessageNoSHA = "Redacted by CloudQuery"
const redactedByCQJSONName = "redacted_by_cloudquery"

const internalColumnPrefix = "_cq_"

func isInternalColumn(name string) bool {
	return strings.HasPrefix(name, internalColumnPrefix)
}

func isPrimaryKeyField(f arrow.Field) bool {
	idx := f.Metadata.FindKey(schema.MetadataPrimaryKey)
	return idx >= 0 && f.Metadata.Values()[idx] == schema.MetadataTrue
}

// hashValue returns the hex SHA-256 of raw, or its HMAC-SHA256 when hashKey is set.
func hashValue(raw, hashKey []byte) string {
	if len(hashKey) == 0 {
		sum := sha256.Sum256(raw)
		return hex.EncodeToString(sum[:])
	}
	mac := hmac.New(sha256.New, hashKey)
	mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}

func redactValue(raw []byte, includeSHA bool, hashKey []byte) string {
	if includeSHA {
		return redactedByCQMessage + " " + hashValue(raw, hashKey)
	}
	return redactedByCQMessageNoSHA
}

func (r *RecordUpdater) RemoveColumns(columnNames []string) (arrow.RecordBatch, error) {
	plainCols, jsonCols := r.splitJSONColumns(columnNames)

	if len(plainCols) > 0 {
		colIndices, err := r.colIndicesByNames(plainCols)
		if err != nil {
			return nil, err
		}
		if len(colIndices) == int(r.record.NumCols()) {
			return nil, errors.New("cannot remove all columns")
		}

		oldRecord := r.record.Columns()
		newColumns := make([]arrow.Array, 0, len(oldRecord)-len(colIndices))
		for i, column := range oldRecord {
			if _, ok := colIndices[i]; ok {
				continue
			}
			newColumns = append(newColumns, column)
		}

		r.record = array.NewRecordBatch(r.schemaUpdater.RemoveColumnIndices(colIndices), newColumns, r.record.NumRows())
	}

	if len(jsonCols) > 0 {
		for i, jcs := range r.jsonColIndicesByNames(jsonCols) {
			bld := types.NewJSONBuilder(memory.NewGoAllocator())
			col := r.record.Column(i)
			for j := 0; j < col.Len(); j++ {
				if !col.IsValid(j) {
					bld.AppendNull()
					continue
				}
				valStr := col.ValueStr(j)
				if gjson.Valid(valStr) {
					for _, jc := range jcs {
						if val, err := sjson.Delete(valStr, jc.columnPath); err == nil {
							valStr = val
						}
					}
				}
				bld.AppendBytes([]byte(valStr))
			}

			rec, err := r.record.SetColumn(i, bld.NewJSONArray())
			if err != nil {
				return nil, err
			}
			r.record = rec
		}
	}
	return r.record, nil
}

func (r *RecordUpdater) AddLiteralStringColumn(columnName, columnValue string, position int) (arrow.RecordBatch, error) {
	if position == -1 {
		position = int(r.record.NumCols())
	}
	if position < 0 || position > int(r.record.NumCols()) {
		return nil, fmt.Errorf("invalid position %v", position)
	}

	newColumns := make([]arrow.Array, 0, int(r.record.NumCols())+1)
	for i := 0; i < int(r.record.NumCols()); i++ {
		if i == position {
			newColumns = append(newColumns, r.buildStringColumn(columnValue, int(r.record.NumRows())))
		}
		newColumns = append(newColumns, r.record.Column(i))
	}
	if position == int(r.record.NumCols()) {
		newColumns = append(newColumns, r.buildStringColumn(columnValue, int(r.record.NumRows())))
	}
	newSchema, err := r.schemaUpdater.AddStringColumnAtPos(columnName, position, false)
	if err != nil {
		return nil, err
	}
	r.record = array.NewRecordBatch(newSchema, newColumns, r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) AddTimestampColumn(columnName string, position int) (arrow.RecordBatch, error) {
	if position == -1 {
		position = int(r.record.NumCols())
	}
	if position < 0 || position > int(r.record.NumCols()) {
		return nil, fmt.Errorf("invalid position %v", position)
	}
	timeVal := time.Now()

	newColumns := make([]arrow.Array, 0, int(r.record.NumCols())+1)
	for i := 0; i < int(r.record.NumCols()); i++ {
		if i == position {
			newColumns = append(newColumns, r.buildCurrentTimestampColumn(timeVal, int(r.record.NumRows())))
		}
		newColumns = append(newColumns, r.record.Column(i))
	}
	if position == int(r.record.NumCols()) {
		newColumns = append(newColumns, r.buildCurrentTimestampColumn(timeVal, int(r.record.NumRows())))
	}
	newSchema, err := r.schemaUpdater.AddTimestampColumnAtPos(columnName, position, true)
	if err != nil {
		return nil, err
	}
	r.record = array.NewRecordBatch(newSchema, newColumns, r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) ObfuscateSensitiveColumns(includeSHA bool) (arrow.RecordBatch, error) {
	if r.record.Schema() == nil {
		return nil, errors.New("record schema is nil")
	}
	s, ok := r.record.Schema().Metadata().GetValue(schema.MetadataTableSensitiveColumns)
	if !ok {
		return r.record, nil
	}
	var sensitiveColumnsArr []string
	err := json.Unmarshal([]byte(s), &sensitiveColumnsArr)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal sensitive columns: %w", err)
	}
	if len(sensitiveColumnsArr) == 0 {
		return r.record, nil
	}
	return r.ObfuscateColumns(sensitiveColumnsArr, includeSHA, nil)
}

func (r *RecordUpdater) DropRows(columnNames []string, value *string) (arrow.RecordBatch, error) {
	cols := r.record.Columns()

	rowsToDrop := make(map[int]bool)
	for j, column := range cols {
		if !slices.Contains(columnNames, r.record.ColumnName(j)) {
			continue
		}
		for i := range column.Len() {
			// check if i in map already, if so, keep going
			if rowsToDrop[i] {
				continue
			}
			// If Value specified by the user is nil, and Column is null, we drop the row.
			// Or if Value specified by the user is not nil, and Column is valid and equal to the Value, we drop the row.
			if column.IsNull(i) && value == nil || value != nil && column.IsValid(i) && column.ValueStr(i) == *value {
				rowsToDrop[i] = true
			}
		}
	}
	if len(rowsToDrop) == 0 {
		return r.record, nil
	}
	newRowLen := int(r.record.NumRows()) - len(rowsToDrop)
	rowSlices := make([]arrow.RecordBatch, 0, newRowLen)

	// This section builds slices of rows that are not to be dropped.
	currentSliceStart := -1
	for row := range r.record.NumRows() {
		if !rowsToDrop[int(row)] {
			if currentSliceStart == -1 {
				currentSliceStart = int(row)
			}
			// This handles the edge case of checking the last row
			if row == r.record.NumRows()-1 && currentSliceStart != -1 {
				rowSlices = append(rowSlices, r.record.NewSlice(int64(currentSliceStart), row+1))
			}
			continue
		}
		// if we reach here, it means that the current row is supposed to be dropped, so we create a NewSlice and reset currentSliceStart
		if currentSliceStart != -1 {
			rowSlices = append(rowSlices, r.record.NewSlice(int64(currentSliceStart), row))
			currentSliceStart = -1
		}
	}
	concatenatedCols := make([]arrow.Array, int(r.record.NumCols()))
	for i := range r.record.NumCols() {
		var colChunks []arrow.Array
		for _, slice := range rowSlices {
			colChunks = append(colChunks, slice.Column(int(i)))
		}

		if len(rowSlices) > 0 {
			concat, err := array.Concatenate(colChunks, memory.DefaultAllocator)
			if err != nil {
				return nil, fmt.Errorf("failed to concatenate arrays: %w", err)
			}
			concatenatedCols[i] = concat
		} else {
			builder := array.NewBuilder(memory.DefaultAllocator, r.record.Column(int(i)).DataType())
			concatenatedCols[i] = builder.NewArray()
		}
	}

	r.record = array.NewRecordBatch(r.record.Schema(), concatenatedCols, int64(newRowLen))
	return r.record, nil
}

// ObfuscateColumns replaces the listed columns with a redaction marker. When hashKey is set, the marker's hash is
// an HMAC-SHA256 under that key instead of a plain SHA-256.
func (r *RecordUpdater) ObfuscateColumns(columnNames []string, includeSHA bool, hashKey []byte) (arrow.RecordBatch, error) {
	plainCols, jsonCols := r.splitJSONColumns(columnNames)

	plainColIndex, err := r.colIndicesByNames(plainCols)
	if err != nil {
		return nil, err
	}
	jsonColIndex := r.jsonColIndicesByNames(jsonCols)

	oldRecord := r.record.Columns()
	newColumns := make([]arrow.Array, 0, len(oldRecord))
	for i, column := range oldRecord {
		if _, ok := plainColIndex[i]; ok {
			if column.DataType().ID() == arrow.STRING {
				newColumns = append(newColumns, r.obfuscateColumn(column, includeSHA, hashKey))
				continue
			}
			if _, ok := column.DataType().(*types.JSONType); ok {
				newColumns = append(newColumns, r.obfuscateEntireJSONColumn(column, includeSHA, hashKey))
				continue
			}
			if column.DataType().ID() == arrow.BINARY {
				newColumns = append(newColumns, r.obfuscateBinaryColumn(column, includeSHA, hashKey))
				continue
			}
			return nil, fmt.Errorf("column %v is not a string, binary or JSON column", r.record.ColumnName(i))
		}

		jcs, ok := jsonColIndex[i]
		if !ok {
			newColumns = append(newColumns, column)
			continue
		}

		if _, ok := column.DataType().(*types.JSONType); !ok {
			return nil, fmt.Errorf("column %v is not a JSON column", r.record.ColumnName(i))
		}

		newColumns = append(newColumns, r.obfuscateJSONColumns(column, jcs, includeSHA, hashKey))
	}

	r.record = array.NewRecordBatch(r.record.Schema(), newColumns, r.record.NumRows())

	return r.record, nil
}

func (r *RecordUpdater) ObfuscateColumnsExcept(keepColumns []string, includeSHA bool, unmatched string) (arrow.RecordBatch, error) {
	keepWhole := make(map[string]struct{})
	keepSub := make(map[string][][]string)
	for _, c := range keepColumns {
		if idx := strings.Index(c, "."); idx > -1 {
			col := c[:idx]
			keepSub[col] = append(keepSub[col], splitJSONPath(c[idx+1:]))
			continue
		}
		keepWhole[c] = struct{}{}
	}

	oldColumns := r.record.Columns()
	fields := r.record.Schema().Fields()

	if err := r.validateKeepColumnsExist(keepWhole, keepSub); err != nil {
		return nil, err
	}
	if err := r.validatePrimaryKeysSurvive(keepWhole, keepSub, includeSHA, unmatched); err != nil {
		return nil, err
	}

	newFields := make([]arrow.Field, 0, len(oldColumns))
	newColumns := make([]arrow.Array, 0, len(oldColumns))

	for i, column := range oldColumns {
		name := r.record.ColumnName(i)
		_, isJSON := column.DataType().(*types.JSONType)
		_, keptWhole := keepWhole[name]

		switch {
		case isInternalColumn(name):
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, column)
		case keptWhole:
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, column)
		case len(keepSub[name]) > 0:
			if !isJSON {
				return nil, fmt.Errorf("column %q is referenced with a nested path in the allowlist but is not a JSON column", name)
			}
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, r.redactJSONColumnExcept(column, keepSub[name], includeSHA, unmatched))
		case unmatched == spec.UnmatchedDrop:
		case column.DataType().ID() == arrow.STRING:
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, r.obfuscateColumn(column, includeSHA, nil))
		case isJSON:
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, r.obfuscateEntireJSONColumn(column, includeSHA, nil))
		case column.DataType().ID() == arrow.BINARY:
			newFields = append(newFields, fields[i])
			newColumns = append(newColumns, r.obfuscateBinaryColumn(column, includeSHA, nil))
		}
	}

	if len(newColumns) == 0 {
		return nil, errors.New("obfuscate_columns_except would drop every column; allowlist at least one column")
	}

	md := r.record.Schema().Metadata()
	newSchema := arrow.NewSchema(newFields, &md)
	r.record = array.NewRecordBatch(newSchema, newColumns, r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) validateKeepColumnsExist(keepWhole map[string]struct{}, keepSub map[string][][]string) error {
	present := make(map[string]struct{}, r.record.NumCols())
	for i := 0; i < int(r.record.NumCols()); i++ {
		present[r.record.ColumnName(i)] = struct{}{}
	}
	var missing []string
	for name := range keepWhole {
		if _, ok := present[name]; !ok {
			missing = append(missing, name)
		}
	}
	for name := range keepSub {
		if _, ok := present[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("obfuscate_columns_except allowlist references unknown column(s): %s", strings.Join(missing, ", "))
	}
	return nil
}

func (r *RecordUpdater) validatePrimaryKeysSurvive(keepWhole map[string]struct{}, keepSub map[string][][]string, includeSHA bool, unmatched string) error {
	fields := r.record.Schema().Fields()
	for i := 0; i < int(r.record.NumCols()); i++ {
		name := r.record.ColumnName(i)
		if isInternalColumn(name) || !isPrimaryKeyField(fields[i]) {
			continue
		}
		if _, ok := keepWhole[name]; ok {
			continue
		}
		col := r.record.Column(i)
		_, isJSON := col.DataType().(*types.JSONType)
		if _, ok := keepSub[name]; ok && isJSON {
			continue
		}
		redactable := col.DataType().ID() == arrow.STRING || col.DataType().ID() == arrow.BINARY || isJSON
		switch {
		case unmatched == spec.UnmatchedDrop:
			return fmt.Errorf("primary-key column %q is not on the allowlist; with unmatched=drop it would be removed and break row identity at the destination; add %q to the allowlist", name, name)
		case !redactable:
			return fmt.Errorf("primary-key column %q has type %s that cannot be redacted in place, so it would be dropped and break row identity at the destination; add %q to the allowlist", name, col.DataType(), name)
		case !includeSHA:
			return fmt.Errorf("primary-key column %q is not on the allowlist; with include_sha=false its redacted value is identical for every row and would break upserts at the destination; add %q to the allowlist or use include_sha=true", name, name)
		}
	}
	return nil
}

func (*RecordUpdater) redactJSONColumnExcept(column arrow.Array, patterns [][]string, includeSHA bool, unmatched string) arrow.Array {
	bld := types.NewJSONBuilder(memory.NewGoAllocator())
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}
		s := column.ValueStr(i)
		out, err := redactJSONExcept(s, patterns, includeSHA, unmatched)
		if err != nil {
			fallback, ok := entireJSONRedaction([]byte(s), includeSHA, nil)
			if !ok {
				bld.AppendNull()
				continue
			}
			out = string(fallback)
		}
		bld.AppendBytes([]byte(out))
	}
	return bld.NewJSONArray()
}

func redactJSONExcept(jsonStr string, patterns [][]string, includeSHA bool, unmatched string) (string, error) {
	dec := json.NewDecoder(strings.NewReader(jsonStr))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}

	v, keep := walkRedactExcept(v, nil, patterns, includeSHA, unmatched)
	if !keep {
		return "null", nil
	}

	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

func walkRedactExcept(node any, path []string, patterns [][]string, includeSHA bool, unmatched string) (any, bool) {
	if pathKept(path, patterns) {
		return node, true
	}
	switch n := node.(type) {
	case map[string]any:
		if !pathLeadsToKeep(path, patterns) {
			return deadNode(node, includeSHA, unmatched)
		}
		for k, val := range n {
			child, keep := walkRedactExcept(val, appendPath(path, k), patterns, includeSHA, unmatched)
			if keep {
				n[k] = child
			} else {
				delete(n, k)
			}
		}
		return n, true
	case []any:
		if !pathLeadsToKeep(path, patterns) {
			return deadNode(node, includeSHA, unmatched)
		}
		out := n[:0]
		for i, val := range n {
			child, keep := walkRedactExcept(val, appendPath(path, strconv.Itoa(i)), patterns, includeSHA, unmatched)
			if keep {
				out = append(out, child)
			}
		}
		return out, true
	case nil:
		return nil, unmatched != spec.UnmatchedDrop
	default:
		return deadNode(node, includeSHA, unmatched)
	}
}

func deadNode(node any, includeSHA bool, unmatched string) (any, bool) {
	switch unmatched {
	case spec.UnmatchedDrop:
		return nil, false
	case spec.UnmatchedCollapse:
		raw, _ := json.Marshal(node)
		return redactValue(raw, includeSHA, nil), true
	default:
		return redactAllLeaves(node, includeSHA), true
	}
}

func redactAllLeaves(node any, includeSHA bool) any {
	switch n := node.(type) {
	case map[string]any:
		for k, val := range n {
			n[k] = redactAllLeaves(val, includeSHA)
		}
		return n
	case []any:
		for i, val := range n {
			n[i] = redactAllLeaves(val, includeSHA)
		}
		return n
	case nil:
		return nil
	default:
		raw, _ := json.Marshal(node)
		return redactValue(raw, includeSHA, nil)
	}
}

func pathLeadsToKeep(path []string, patterns [][]string) bool {
	for _, pat := range patterns {
		if len(pat) <= len(path) {
			continue
		}
		match := true
		for i := range path {
			if pat[i] == "#" {
				if !isArrayIndex(path[i]) {
					match = false
					break
				}
				continue
			}
			if pat[i] != path[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func appendPath(path []string, seg string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = seg
	return out
}

func pathKept(path []string, patterns [][]string) bool {
	for _, pat := range patterns {
		if patternIsPrefix(pat, path) {
			return true
		}
	}
	return false
}

func patternIsPrefix(pat, path []string) bool {
	if len(pat) > len(path) {
		return false
	}
	for i := range pat {
		if pat[i] == "#" {
			if !isArrayIndex(path[i]) {
				return false
			}
			continue
		}
		if pat[i] != path[i] {
			return false
		}
	}
	return true
}

func isArrayIndex(seg string) bool {
	if seg == "" {
		return false
	}
	for _, r := range seg {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func splitJSONPath(p string) []string {
	var segs []string
	var cur strings.Builder
	for i := 0; i < len(p); i++ {
		if p[i] == '\\' && i+1 < len(p) && p[i+1] == '.' {
			cur.WriteByte('.')
			i++
			continue
		}
		if p[i] == '.' {
			segs = append(segs, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(p[i])
	}
	segs = append(segs, cur.String())
	return segs
}

func (r *RecordUpdater) AddPrimaryKeys(columnNames []string) (arrow.RecordBatch, error) {
	newSchema, err := r.schemaUpdater.AddPrimaryKeys(columnNames)
	if err != nil {
		return nil, err
	}
	r.record = array.NewRecordBatch(newSchema, r.record.Columns(), r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) ChangeTableName(newTableNamePattern string) (arrow.RecordBatch, error) {
	newSchema, err := r.schemaUpdater.ChangeTableName(newTableNamePattern)
	if err != nil {
		return nil, err
	}
	r.record = array.NewRecordBatch(newSchema, r.record.Columns(), r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) RenameColumn(oldName, newName string) (arrow.RecordBatch, error) {
	newSchema, err := r.schemaUpdater.RenameColumn(oldName, newName)
	if err != nil {
		return nil, err
	}
	r.record = array.NewRecordBatch(newSchema, r.record.Columns(), r.record.NumRows())
	return r.record, nil
}

func (r *RecordUpdater) ChangeCase(caseType string, columnNames []string, includeKeys bool) (arrow.RecordBatch, error) {
	plainCols, jsonCols := r.splitJSONColumns(columnNames)

	plainColIndex, err := r.colIndicesByNames(plainCols)
	if err != nil {
		return nil, err
	}
	jsonColIndex := r.jsonColIndicesByNames(jsonCols)

	caser := strings.ToLower
	if caseType == spec.KindUppercase {
		caser = strings.ToUpper
	}

	oldRecord := r.record.Columns()
	newColumns := make([]arrow.Array, 0, len(oldRecord))
	for i, column := range oldRecord {
		if _, ok := plainColIndex[i]; ok {
			if column.DataType().ID() == arrow.STRING {
				newColumns = append(newColumns, r.changeColumnCase(column, caser))
				continue
			}
			if _, ok := column.DataType().(*types.JSONType); ok {
				newColumns = append(newColumns, r.changeCaseEntireJSONColumn(column, caser, includeKeys))
				continue
			}
			return nil, fmt.Errorf("column %v is not a string or JSON column", r.record.ColumnName(i))
		}

		jcs, ok := jsonColIndex[i]
		if !ok {
			newColumns = append(newColumns, column)
			continue
		}

		if _, ok := column.DataType().(*types.JSONType); !ok {
			return nil, fmt.Errorf("column %v is not a JSON column", r.record.ColumnName(i))
		}

		newColumns = append(newColumns, r.chanceCaseJSONColumns(column, jcs, caser))
	}

	r.record = array.NewRecordBatch(r.record.Schema(), newColumns, r.record.NumRows())

	return r.record, nil
}

func (r *RecordUpdater) colIndicesByNames(columnNames []string) (map[int]struct{}, error) {
	colNameMap := make(map[string]struct{})
	for _, columnName := range columnNames {
		colNameMap[columnName] = struct{}{}
	}

	colIndexes := make(map[int]struct{})
	for i := 0; i < int(r.record.NumCols()); i++ {
		colName := r.record.ColumnName(i)
		if _, ok := colNameMap[colName]; ok {
			colIndexes[i] = struct{}{}
			delete(colNameMap, colName)
		}
	}
	if len(colNameMap) > 0 {
		missingColumns := make([]string, 0, len(colNameMap))
		for colName := range colNameMap {
			missingColumns = append(missingColumns, colName)
		}
		return nil, fmt.Errorf("columns %v not found", strings.Join(missingColumns, ", "))
	}

	return colIndexes, nil
}

type jsonColumn struct {
	columnName string
	columnPath string
}

func (r *RecordUpdater) jsonColIndicesByNames(columns map[string]jsonColumn) map[int][]jsonColumn {
	colNameMap := make(map[int][]jsonColumn)
	for i := 0; i < int(r.record.NumCols()); i++ {
		for _, jc := range columns {
			if jc.columnName == r.record.ColumnName(i) {
				if _, ok := colNameMap[i]; !ok {
					colNameMap[i] = []jsonColumn{jc}
				} else {
					colNameMap[i] = append(colNameMap[i], jc)
				}
			}
		}
	}
	return colNameMap
}

func (*RecordUpdater) buildStringColumn(literalValue string, numRows int) arrow.Array {
	bld := array.NewStringBuilder(memory.DefaultAllocator)
	for i := 0; i < numRows; i++ {
		bld.AppendString(literalValue)
	}
	return bld.NewStringArray()
}

func (*RecordUpdater) buildCurrentTimestampColumn(t time.Time, numRows int) arrow.Array {
	ts, _ := arrow.TimestampFromTime(t, arrow.Microsecond)
	syncTimeBldr := array.NewTimestampBuilder(memory.DefaultAllocator, &arrow.TimestampType{Unit: arrow.Microsecond, TimeZone: "UTC"})
	for i := 0; i < numRows; i++ {
		syncTimeBldr.Append(ts)
	}
	return syncTimeBldr.NewArray()
}

func (*RecordUpdater) obfuscateColumn(column arrow.Array, includeSHA bool, hashKey []byte) arrow.Array {
	bld := array.NewStringBuilder(memory.DefaultAllocator)
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}
		bld.AppendString(redactValue([]byte(column.ValueStr(i)), includeSHA, hashKey))
	}
	return bld.NewStringArray()
}

func (*RecordUpdater) obfuscateJSONColumns(column arrow.Array, jcs []jsonColumn, includeSHA bool, hashKey []byte) arrow.Array {
	bld := types.NewJSONBuilder(memory.NewGoAllocator())
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}

		str := column.ValueStr(i)
		for _, jc := range jcs {
			val := gjson.Get(column.ValueStr(i), jc.columnPath)
			// todo: Currently nested types will create a single SHA hash for all matched array elements. Consider changing this to hash for each element separately.
			if val.Exists() {
				raw := []byte(val.Raw)
				if len(hashKey) > 0 && val.Type == gjson.String {
					// A keyed hash covers the string itself, not its JSON quotes, so it matches the same value in a plain column.
					raw = []byte(val.Str)
				}
				if modified, err := sjson.Set(str, jc.columnPath, redactValue(raw, includeSHA, hashKey)); err == nil {
					str = modified
					continue
				}
			}
		}
		bld.AppendBytes([]byte(str))
	}
	return bld.NewJSONArray()
}

func (*RecordUpdater) obfuscateBinaryColumn(column arrow.Array, includeSHA bool, hashKey []byte) arrow.Array {
	bld := array.NewBinaryBuilder(memory.DefaultAllocator, &arrow.BinaryType{})
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}
		bc, ok := column.(*array.Binary)
		if !ok {
			bld.AppendNull()
			continue
		}
		bld.Append([]byte(redactValue(bc.Value(i), includeSHA, hashKey)))
	}
	return bld.NewBinaryArray()
}

func entireJSONRedaction(raw []byte, includeSHA bool, hashKey []byte) ([]byte, bool) {
	marker := redactedByCQMessageNoSHA
	if includeSHA {
		marker = hashValue(raw, hashKey)
	}
	out, err := sjson.Set("{}", redactedByCQJSONName, marker)
	if err != nil {
		return nil, false
	}
	return []byte(out), true
}

func (*RecordUpdater) obfuscateEntireJSONColumn(column arrow.Array, includeSHA bool, hashKey []byte) arrow.Array {
	bld := types.NewJSONBuilder(memory.NewGoAllocator())
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}
		if out, ok := entireJSONRedaction([]byte(column.ValueStr(i)), includeSHA, hashKey); ok {
			bld.AppendBytes(out)
		} else {
			bld.AppendNull()
		}
	}
	return bld.NewJSONArray()
}

func (r *RecordUpdater) splitJSONColumns(columnNames []string) (plainCols []string, jsonCols map[string]jsonColumn) {
	plainColMap := make(map[string]struct{})
	jsonColMap := make(map[string]jsonColumn)
	for _, columnName := range columnNames {
		if idx := strings.Index(columnName, "."); idx > -1 {
			jsonColMap[columnName] = jsonColumn{columnName: columnName[:idx], columnPath: columnName[idx+1:]}
		} else {
			plainColMap[columnName] = struct{}{}
		}
	}

	for i := 0; i < int(r.record.NumCols()); i++ {
		if _, ok := plainColMap[r.record.ColumnName(i)]; ok {
			plainCols = append(plainCols, r.record.ColumnName(i))
			continue
		}
	}

	for k, jc := range jsonColMap {
		if slices.Contains(plainCols, jc.columnName) {
			delete(jsonColMap, k)
		}
	}
	jsonCols = make(map[string]jsonColumn)
	for i := 0; i < int(r.record.NumCols()); i++ {
		for _, jc := range jsonColMap {
			if jc.columnName == r.record.ColumnName(i) {
				jsonCols[jc.columnName+"."+jc.columnPath] = jc
			}
		}
	}

	return plainCols, jsonCols
}

func (*RecordUpdater) changeColumnCase(column arrow.Array, caser func(string) string) arrow.Array {
	bld := array.NewStringBuilder(memory.DefaultAllocator)
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}
		bld.AppendString(caser(column.ValueStr(i)))
	}
	return bld.NewStringArray()
}

func (*RecordUpdater) chanceCaseJSONColumns(column arrow.Array, jcs []jsonColumn, caser func(string) string) arrow.Array {
	bld := types.NewJSONBuilder(memory.NewGoAllocator())
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}

		str := column.ValueStr(i)
		for _, jc := range jcs {
			val := gjson.Get(column.ValueStr(i), jc.columnPath)
			if val.Exists() && val.Type == gjson.String {
				if modified, err := sjson.Set(str, jc.columnPath, caser(val.Str)); err == nil {
					str = modified
					continue
				}
			}
		}
		bld.AppendBytes([]byte(str))
	}
	return bld.NewJSONArray()
}

func (*RecordUpdater) changeCaseEntireJSONColumn(column arrow.Array, caser func(string) string, includeKeys bool) arrow.Array {
	bld := types.NewJSONBuilder(memory.NewGoAllocator())
	jc := newJSONCaser(caser, includeKeys)
	var dst []byte
	for i := 0; i < column.Len(); i++ {
		if !column.IsValid(i) {
			bld.AppendNull()
			continue
		}

		str := column.ValueStr(i)
		if !gjson.Valid(str) {
			bld.AppendBytes([]byte(str))
			continue
		}
		dst = jc.append(dst[:0], gjson.Parse(str))
		bld.AppendBytes(dst)
	}
	return bld.NewJSONArray()
}

// jsonCaser re-encodes JSON in order, casing string values (and keys if includeKeys) and copying everything else raw.
// Strings the caser leaves unchanged are copied raw too, so their original escapes are kept.
type jsonCaser struct {
	caser       func(string) string
	includeKeys bool
	buf         bytes.Buffer
	enc         *json.Encoder
}

func newJSONCaser(caser func(string) string, includeKeys bool) *jsonCaser {
	jc := &jsonCaser{caser: caser, includeKeys: includeKeys}
	jc.enc = json.NewEncoder(&jc.buf)
	jc.enc.SetEscapeHTML(false)
	return jc
}

func (jc *jsonCaser) append(dst []byte, v gjson.Result) []byte {
	switch {
	case v.IsObject():
		dst = append(dst, '{')
		first := true
		v.ForEach(func(k, val gjson.Result) bool {
			if !first {
				dst = append(dst, ',')
			}
			first = false
			if jc.includeKeys {
				dst = jc.appendString(dst, k)
			} else {
				dst = append(dst, k.Raw...)
			}
			dst = append(dst, ':')
			dst = jc.append(dst, val)
			return true
		})
		return append(dst, '}')
	case v.IsArray():
		dst = append(dst, '[')
		first := true
		v.ForEach(func(_, val gjson.Result) bool {
			if !first {
				dst = append(dst, ',')
			}
			first = false
			dst = jc.append(dst, val)
			return true
		})
		return append(dst, ']')
	case v.Type == gjson.String:
		return jc.appendString(dst, v)
	default:
		return append(dst, v.Raw...)
	}
}

func (jc *jsonCaser) appendString(dst []byte, v gjson.Result) []byte {
	cased := jc.caser(v.Str)
	if cased == v.Str {
		return append(dst, v.Raw...)
	}
	jc.buf.Reset()
	_ = jc.enc.Encode(cased)
	return append(dst, bytes.TrimRight(jc.buf.Bytes(), "\n")...)
}
