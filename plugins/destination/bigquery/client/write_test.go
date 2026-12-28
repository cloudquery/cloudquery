package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloud.google.com/go/bigquery"
	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/option"
)

func TestWriteTableBatchReusesInsertIDsOnRetry(t *testing.T) {
	var requests [][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Rows []struct {
				InsertID string `json:"insertId"`
			} `json:"rows"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		insertIDs := make([]string, len(body.Rows))
		for i, row := range body.Rows {
			insertIDs[i] = row.InsertID
		}
		requests = append(requests, insertIDs)

		w.Header().Set("Content-Type", "application/json")
		if len(requests) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":503,"errors":[{"reason":"backendError"}]}}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	bq, err := bigquery.NewClient(t.Context(), "project", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	require.NoError(t, err)
	defer bq.Close()

	spec := Spec{ProjectID: "project", DatasetID: "dataset"}
	c := &Client{logger: zerolog.Nop(), spec: spec, client: bq}
	c.embeddingsClient = NewEmbeddingsClient(c, &c.spec)

	builder := array.NewRecordBuilder(memory.DefaultAllocator, arrow.NewSchema([]arrow.Field{{Name: "id", Type: arrow.PrimitiveTypes.Int64}}, nil))
	defer builder.Release()
	builder.Field(0).(*array.Int64Builder).AppendValues([]int64{1, 1}, nil)
	record := builder.NewRecordBatch()
	defer record.Release()

	require.NoError(t, c.WriteTableBatch(t.Context(), "table", message.WriteInserts{{Record: record}}))

	require.Len(t, requests, 2)
	require.Len(t, requests[0], 2)
	require.NotEmpty(t, requests[0][0])
	require.NotEmpty(t, requests[0][1])
	require.NotEqual(t, requests[0][0], requests[0][1])
	require.Equal(t, requests[0], requests[1])
}
