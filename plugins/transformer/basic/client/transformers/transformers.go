package transformers

import (
	"fmt"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/cloudquery/plugins/transformer/basic/client/recordupdater"
	"github.com/cloudquery/cloudquery/plugins/transformer/basic/client/spec"
	"github.com/cloudquery/cloudquery/plugins/transformer/basic/client/tablematcher"
)

type TransformationFn = func(arrow.RecordBatch) (arrow.RecordBatch, error)
type SchemaTransformationFn = func(*arrow.Schema) (*arrow.Schema, error)

type Transformer struct {
	matcher  *tablematcher.TableMatcher
	fn       TransformationFn
	schemaFn SchemaTransformationFn
}

func NewFromSpec(sp spec.TransformationSpec) (*Transformer, error) {
	tr := &Transformer{matcher: tablematcher.New(sp.Tables)}

	switch sp.Kind {
	case spec.KindAddColumn:
		tr.fn = AddLiteralStringColumnAsLastColumn(sp.Name, *sp.Value)
	case spec.KindAddTimestampColumn:
		tr.fn = AddTimestampColumnAsLastColumn(sp.Name)
	case spec.KindRemoveColumns:
		tr.fn = RemoveColumns(sp.Columns)
	case spec.KindAddPrimaryKeys:
		tr.fn = AddPrimaryKeys(sp.Columns)
	case spec.KindObfuscateColumns:
		tr.fn = ObfuscateColumns(sp.Columns, sp.ShouldIncludeSHA(), []byte(sp.HashKey))
	case spec.KindObfuscateColumnsExcept:
		tr.fn = ObfuscateColumnsExcept(sp.Columns, sp.ShouldIncludeSHA(), sp.UnmatchedMode())
	case spec.KindChangeTableNames:
		tr.fn = ChangeTableName(sp.NewTableNameTemplate)
	case spec.KindRenameColumn:
		tr.fn = RenameColumn(sp.Name, *sp.Value)
	case spec.KindObfuscateSensitiveColumns:
		tr.fn = ObfuscateSensitiveColumns(sp.ShouldIncludeSHA())
	case spec.KindUppercase, spec.KindLowercase:
		tr.fn = ChangeCase(sp.Kind, sp.Columns, sp.IncludeKeys)
	case spec.KindDropRows:
		tr.fn = DropRows(sp.Columns, sp.Value)
	default:
		return nil, fmt.Errorf("unknown transformation kind: %s", sp.Kind)
	}

	tr.schemaFn = transformSchema(tr.fn)

	return tr, nil
}

func (tr *Transformer) Transform(record arrow.RecordBatch) (arrow.RecordBatch, error) {
	// Passthrough if the record's table is not a match to any of the spec's
	// tablepatterns, but error if the record doesn't have table metadata.
	isMatch, err := tr.matcher.IsSchemasTableMatch(record.Schema())
	if err != nil {
		return nil, err
	}
	if !isMatch {
		return record, nil
	}
	// Apply the specific transformation kind
	return tr.fn(record)
}

func (tr *Transformer) TransformSchema(schema *arrow.Schema) (*arrow.Schema, error) {
	// Passthrough if the record's table is not a match to any of the spec's
	// tablepatterns, but error if the record doesn't have table metadata.
	isMatch, err := tr.matcher.IsSchemasTableMatch(schema)
	if err != nil {
		return nil, err
	}
	if !isMatch {
		return schema, nil
	}

	if tr.schemaFn == nil {
		return schema, nil
	}
	return tr.schemaFn(schema)
}

func AddLiteralStringColumnAsLastColumn(name, value string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).AddLiteralStringColumn(name, value, -1)
	}
}

func AddTimestampColumnAsLastColumn(name string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).AddTimestampColumn(name, -1)
	}
}

func RemoveColumns(columnNames []string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).RemoveColumns(columnNames)
	}
}

func AddPrimaryKeys(columnNames []string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).AddPrimaryKeys(columnNames)
	}
}
func ObfuscateSensitiveColumns(includeSHA bool) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).ObfuscateSensitiveColumns(includeSHA)
	}
}

func DropRows(columnNames []string, value *string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).DropRows(columnNames, value)
	}
}
func ObfuscateColumns(columnNames []string, includeSHA bool, hashKey []byte) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).ObfuscateColumns(columnNames, includeSHA, hashKey)
	}
}

func ObfuscateColumnsExcept(columnNames []string, includeSHA bool, unmatched string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).ObfuscateColumnsExcept(columnNames, includeSHA, unmatched)
	}
}

func ChangeTableName(newTableNamePattern string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).ChangeTableName(newTableNamePattern)
	}
}

func RenameColumn(oldName, newName string) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).RenameColumn(oldName, newName)
	}
}

func ChangeCase(caseType string, columnNames []string, includeKeys bool) TransformationFn {
	return func(record arrow.RecordBatch) (arrow.RecordBatch, error) {
		return recordupdater.New(record).ChangeCase(caseType, columnNames, includeKeys)
	}
}

func transformSchema(tf TransformationFn) SchemaTransformationFn {
	return func(schema *arrow.Schema) (*arrow.Schema, error) {
		newRecord, err := tf(makeEmptyRecord(schema))
		if err != nil {
			return nil, err
		}
		return newRecord.Schema(), nil
	}
}

func makeEmptyRecord(s *arrow.Schema) arrow.RecordBatch {
	cols := make([]arrow.Array, 0, len(s.Fields()))
	for _, field := range s.Fields() {
		cols = append(cols, array.NewBuilder(memory.DefaultAllocator, field.Type).NewArray())
	}
	md := s.Metadata()
	return array.NewRecordBatch(arrow.NewSchema(s.Fields(), &md), cols, 0)
}
