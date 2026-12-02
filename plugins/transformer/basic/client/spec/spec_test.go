package spec

import (
	"strings"
	"testing"
)

func TestSetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		input    Spec
		expected Spec
	}{
		{
			name: "Adds * as default pattern",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Columns: []string{"col1"}},
				},
			},
			expected: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Tables: []string{"*"}, Columns: []string{"col1"}},
				},
			},
		},
		{
			name: "Leaves as is if pattern is already set",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Tables: []string{"table1"}, Columns: []string{"col1"}},
				},
			},
			expected: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Tables: []string{"table1"}, Columns: []string{"col1"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.input.SetDefaults()
			if len(tt.input.TransformationSpecs) != len(tt.expected.TransformationSpecs) {
				t.Fatalf("Expected %d transformation specs, got %d", len(tt.expected.TransformationSpecs), len(tt.input.TransformationSpecs))
			}
			for i, spec := range tt.input.TransformationSpecs {
				if len(spec.Tables) != len(tt.expected.TransformationSpecs[i].Tables) {
					t.Errorf("Expected tables %v, got %v", tt.expected.TransformationSpecs[i].Tables, spec.Tables)
				}
			}
		})
	}
}

func TestSetDefaultsIncludeSHA(t *testing.T) {
	s := Spec{
		TransformationSpecs: []TransformationSpec{
			{Kind: KindObfuscateColumns, Columns: []string{"col1"}},
			{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, IncludeSHA: &[]bool{false}[0]},
			{Kind: KindRemoveColumns, Columns: []string{"col1"}},
		},
	}
	s.SetDefaults()

	if got := s.TransformationSpecs[0].IncludeSHA; got == nil || !*got {
		t.Errorf("expected IncludeSHA to default to true, got %v", got)
	}
	if got := s.TransformationSpecs[1].IncludeSHA; got == nil || *got {
		t.Errorf("expected explicit IncludeSHA=false to be preserved, got %v", got)
	}
	if got := s.TransformationSpecs[2].IncludeSHA; got != nil {
		t.Errorf("expected IncludeSHA to stay nil for non-obfuscate kind, got %v", got)
	}
	if !s.TransformationSpecs[0].ShouldIncludeSHA() {
		t.Error("ShouldIncludeSHA() should be true when unset")
	}
	if s.TransformationSpecs[1].ShouldIncludeSHA() {
		t.Error("ShouldIncludeSHA() should be false when explicitly false")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   Spec
		wantErr bool
	}{
		{
			name: "ValidRemoveColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Columns: []string{"col1"}},
				},
			},
			wantErr: false,
		},
		{
			name: "ValidChangeTableNames",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindChangeTableNames, NewTableNameTemplate: "prefix_{{.OldName}}"},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidChangeTableNamesTemplate",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindChangeTableNames, NewTableNameTemplate: "prefix_{{.OldName"},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidRemoveColumnsNoColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidAddColumn",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindAddColumn, Name: "new_col", Value: &[]string{"default"}[0]},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidAddColumnNoName",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindAddColumn, Value: &[]string{"default"}[0]},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidAddTimestampColumn",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindAddTimestampColumn, Name: "col1"},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidAddTimestampColumn",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindAddTimestampColumn},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidAddTimestampColumnValue",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindAddTimestampColumn, Value: &[]string{"default"}[0]},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidObfuscateColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns, Columns: []string{"col1"}},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidObfuscateColumnsNoColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidObfuscateColumnsExcept",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1", "col3.foo.bar.0"}},
				},
			},
			wantErr: false,
		},
		{
			name: "ValidObfuscateColumnsExceptWithIncludeSHA",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, IncludeSHA: &[]bool{false}[0]},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidObfuscateColumnsExceptNoColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidObfuscateColumnsExceptWithName",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, Name: "x"},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidIncludeSHAOnNonObfuscateKind",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Columns: []string{"col1"}, IncludeSHA: &[]bool{true}[0]},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidHashKeyOnObfuscateColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns, Columns: []string{"col1"}, HashKey: testHashKey},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidHashKeyOnObfuscateColumnsExcept",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, HashKey: testHashKey},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidHashKeyWithIncludeSHAFalse",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns, Columns: []string{"col1"}, HashKey: testHashKey, IncludeSHA: &[]bool{false}[0]},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidHashKeyTooShort",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns, Columns: []string{"col1"}, HashKey: "short-key"},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidIncludeKeysOnUppercase",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindUppercase, Columns: []string{"col1"}, IncludeKeys: true},
				},
			},
			wantErr: false,
		},
		{
			name: "ValidIncludeKeysOnLowercase",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindLowercase, Columns: []string{"col1"}, IncludeKeys: true},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidIncludeKeysOnOtherKind",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRemoveColumns, Columns: []string{"col1"}, IncludeKeys: true},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidIncludeKeysOnOnlyJSONPaths",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindLowercase, Columns: []string{"col1.a", "col2.b.c"}, IncludeKeys: true},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidIncludeKeysOnJSONColumnAndPath",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindLowercase, Columns: []string{"col1", "col2.b"}, IncludeKeys: true},
				},
			},
			wantErr: false,
		},
		{
			name: "ValidUnmatchedOnObfuscateColumnsExcept",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, Unmatched: UnmatchedCollapse},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidUnmatchedValue",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumnsExcept, Columns: []string{"col1"}, Unmatched: "nonsense"},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidUnmatchedOnOtherKind",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindObfuscateColumns, Columns: []string{"col1"}, Unmatched: UnmatchedDrop},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidRenameColumn",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRenameColumn, Name: "old_col", Value: &[]string{"new_col"}[0]},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidRenameColumnColumnsProvided",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRenameColumn, Columns: []string{"col1"}},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidRenameColumnNoNameNoValue",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindRenameColumn},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidTransformationKind",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: "invalid_kind"},
				},
			},
			wantErr: true,
		},
		{
			name: "InvalidLowercaseEmptyColumns",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindLowercase, Columns: []string{}},
				},
			},
			wantErr: true,
		},
		{
			name: "ValidLowercase",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindLowercase, Columns: []string{"col1"}},
				},
			},
			wantErr: false,
		},

		{
			name: "ValidDropRows",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindDropRows, Columns: []string{"col1"}},
					{Kind: KindDropRows, Columns: []string{"col1"}, Value: &[]string{"value"}[0]},
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidDropRows",
			input: Spec{
				TransformationSpecs: []TransformationSpec{
					{Kind: KindDropRows},
					{Kind: KindDropRows, Value: &[]string{"value"}[0]},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

const testHashKey = "0123456789abcdef0123456789abcdef"

func TestValidateNeverPrintsHashKey(t *testing.T) {
	key := "secret-key-that-is-too-short"
	s := Spec{TransformationSpecs: []TransformationSpec{
		{Kind: KindObfuscateColumns, Columns: []string{"col1"}, HashKey: key},
		{Kind: KindRemoveColumns, Columns: []string{"col1"}, HashKey: key + key},
	}}
	err := s.Validate()
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), key) {
		t.Errorf("error must not contain the hash key: %v", err)
	}
}
