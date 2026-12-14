```yaml copy
kind: destination
spec:
  name: "azblob"
  path: "cloudquery/azblob"
  registry: "cloudquery"
  version: "VERSION_DESTINATION_AZBLOB"
  send_sync_summary: true
  spec:
    storage_account: "cqazblobtests"
    container: "test"
    path: "path/to/files"

    format: "csv" # options: parquet, json, csv
    format_spec:
      # CSV specific parameters:
      # delimiter: ","
      # skip_header: false
      # Parquet specific parameters:
      # version: "v2Latest"
      # root_repetition: "repeated"
      # max_row_group_length: 1048576 # 1024 * 1024 rows

    # Optional parameters
    # endpoint: "https://cqazblobtests.blob.core.windows.net"
    # compression: "" # options: gzip
    # no_rotate: false
    # batch_size: 10000
    # batch_size_bytes: 52428800 # 50 MiB
    # batch_timeout: 30s
```
