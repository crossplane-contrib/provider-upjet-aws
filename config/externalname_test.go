// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
)

func TestSESV2TenantImportID(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		resource   string
		parameters map[string]any
		want       string
	}{
		{name: "tenant", resource: "aws_sesv2_tenant", parameters: map[string]any{}, want: "example-tenant"},
		{name: "association", resource: "aws_sesv2_tenant_resource_association", parameters: map[string]any{"tenant_name": "example-tenant", "resource_arn": "arn:aws:ses:us-west-1:123456789012:identity/example.com"}, want: "example-tenant|arn:aws:ses:us-west-1:123456789012:identity/example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e, ok := TerraformPluginFrameworkExternalNameConfigs[tc.resource]
			if !ok {
				t.Fatalf("Framework external-name configuration for %s is missing", tc.resource)
			}
			e.SetIdentifierArgumentFn(tc.parameters, "example-tenant")
			got, err := e.GetIDFn(context.Background(), "example-tenant", tc.parameters, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != "" {
				t.Errorf("GetIDFn() = %q, want empty for a Framework schema without id", got)
			}
			got, err = e.GetExternalNameFn(tc.parameters)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSNSPlatformApplicationImportID(t *testing.T) {
	externalName := TerraformPluginSDKExternalNameConfigs["aws_sns_platform_application"]
	if len(externalName.IdentifierFields) != 0 {
		t.Fatalf("IdentifierFields = %v, want none", externalName.IdentifierFields)
	}
	setup := map[string]any{
		"configuration": map[string]any{
			"region": "eu-west-1",
		},
		"client_metadata": map[string]any{
			"account_id": "123456789012",
			"partition":  "aws",
		},
	}

	tests := map[string]struct {
		parameters  map[string]any
		expectedID  string
		expectedErr string
	}{
		"MissingPlatform": {
			parameters:  map[string]any{},
			expectedErr: "platform is required to build the SNS platform application import id",
		},
		"EmptyPlatform": {
			parameters:  map[string]any{"platform": ""},
			expectedErr: "platform is required to build the SNS platform application import id",
		},
		"NonStringPlatform": {
			parameters:  map[string]any{"platform": 1},
			expectedErr: "platform is required to build the SNS platform application import id",
		},
		"ADM": {
			parameters: map[string]any{"platform": "ADM"},
			expectedID: "arn:aws:sns:eu-west-1:123456789012:app/ADM/example-application",
		},
		"APNS": {
			parameters: map[string]any{"platform": "APNS"},
			expectedID: "arn:aws:sns:eu-west-1:123456789012:app/APNS/example-application",
		},
		"APNS_SANDBOX": {
			parameters: map[string]any{"platform": "APNS_SANDBOX"},
			expectedID: "arn:aws:sns:eu-west-1:123456789012:app/APNS_SANDBOX/example-application",
		},
		"GCM": {
			parameters: map[string]any{"platform": "GCM"},
			expectedID: "arn:aws:sns:eu-west-1:123456789012:app/GCM/example-application",
		},
		"WNS": {
			parameters: map[string]any{"platform": "WNS"},
			expectedID: "arn:aws:sns:eu-west-1:123456789012:app/WNS/example-application",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			id, err := externalName.GetIDFn(
				context.Background(),
				"example-application",
				tc.parameters,
				setup,
			)
			if tc.expectedErr != "" {
				if err == nil || err.Error() != tc.expectedErr {
					t.Fatalf("GetIDFn() error = %v, want %q", err, tc.expectedErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetIDFn() error = %v", err)
			}
			if id != tc.expectedID {
				t.Errorf("GetIDFn() = %q, want %q", id, tc.expectedID)
			}
		})
	}
}

func TestRdsIntegration(t *testing.T) {
	const stubIntegrationID = "00000000-0000-0000-0000-000000000000"
	const stubARN = "arn:aws:rds:us-west-2:000000000000:integration:" + stubIntegrationID

	e := rdsIntegration()

	t.Run("SetIdentifierArgumentFn", func(t *testing.T) {
		cases := map[string]struct {
			base         map[string]any
			externalName string
			wantARN      string
		}{
			"ColdStartWithRegion": {
				base:         map[string]any{"region": "us-west-2"},
				externalName: "",
				wantARN:      stubARN,
			},
			"ColdStartWithoutRegion": {
				base:         map[string]any{},
				externalName: "",
				wantARN:      "",
			},
			"WarmStartWithARN": {
				base:         map[string]any{},
				externalName: "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012",
				wantARN:      "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012",
			},
			"WarmStartARNAlreadyPopulated": {
				base:         map[string]any{"arn": "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012"},
				externalName: "some-other-name",
				wantARN:      "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012",
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				e.SetIdentifierArgumentFn(tc.base, tc.externalName)
				got, _ := tc.base["arn"].(string)
				if got != tc.wantARN {
					t.Errorf("base[\"arn\"] = %q, want %q", got, tc.wantARN)
				}
			})
		}
	})

	t.Run("GetIDFn", func(t *testing.T) {
		cases := map[string]struct {
			externalName string
			parameters   map[string]any
			want         string
		}{
			"ColdStartWithRegion": {
				externalName: "",
				parameters:   map[string]any{"region": "us-west-2"},
				want:         stubARN,
			},
			"WarmStartWithARN": {
				externalName: "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012",
				parameters:   map[string]any{"region": "us-east-1"},
				want:         "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012",
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				got, err := e.GetIDFn(context.Background(), tc.externalName, tc.parameters, nil)
				if err != nil {
					t.Fatalf("GetIDFn returned an error: %v", err)
				}
				if got != tc.want {
					t.Errorf("GetIDFn = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("GetExternalNameFn", func(t *testing.T) {
		tfState := map[string]any{"arn": "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012"}
		got, err := e.GetExternalNameFn(tfState)
		if err != nil {
			t.Fatalf("GetExternalNameFn returned an error: %v", err)
		}
		if want := "arn:aws:rds:us-east-1:123456789012:integration:12345678-1234-1234-1234-123456789012"; got != want {
			t.Errorf("GetExternalNameFn = %q, want %q", got, want)
		}
	})
}

func TestEcsTaskDefinitionSetIdentifierArgumentFn(t *testing.T) {
	e := ecsTaskDefinition()

	cases := map[string]struct {
		base         map[string]any
		externalName string
		wantArn      string
	}{
		"ColdStartWithFullARN": {
			base:         map[string]any{},
			externalName: "arn:aws:ecs:us-east-1:123456789012:task-definition/my-service:7",
			wantArn:      "arn:aws:ecs:us-east-1:123456789012:task-definition/my-service:7",
		},
		"ColdStartWithFamilyRevision": {
			base:         map[string]any{},
			externalName: "my-service:7",
			wantArn:      "",
		},
		"ColdStartWithFamilyOnly": {
			base:         map[string]any{},
			externalName: "my-service",
			wantArn:      "",
		},
		"EmptyExternalName": {
			base:         map[string]any{},
			externalName: "",
			wantArn:      "",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e.SetIdentifierArgumentFn(tc.base, tc.externalName)
			got, _ := tc.base["arn"].(string)
			if got != tc.wantArn {
				t.Errorf("base[\"arn\"] = %q, want %q", got, tc.wantArn)
			}
		})
	}
}

func TestGrafanaWorkspaceServiceAccountGetIDFn(t *testing.T) {
	e := grafanaWorkspaceServiceAccount()

	cases := map[string]struct {
		parameters map[string]any
		wantID     string
		wantErr    bool
	}{
		"ColdStartWithPlaceholder": {
			parameters: map[string]any{"workspace_id": "g-abc12345", "service_account_id": "1"},
			wantID:     "g-abc12345,1",
		},
		"CreatedWithRealServiceAccountID": {
			parameters: map[string]any{"workspace_id": "g-abc12345", "service_account_id": "3"},
			wantID:     "g-abc12345,3",
		},
		"MissingWorkspaceID": {
			parameters: map[string]any{"service_account_id": "1"},
			wantErr:    true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := e.GetIDFn(context.Background(), "", tc.parameters, nil)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("GetIDFn() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("GetIDFn() error = %v, want nil", err)
			}
			if got != tc.wantID {
				t.Errorf("GetIDFn() = %q, want %q", got, tc.wantID)
			}
		})
	}
}

func TestGrafanaWorkspaceServiceAccountTokenGetIDFn(t *testing.T) {
	e := grafanaWorkspaceServiceAccountToken()

	cases := map[string]struct {
		parameters map[string]any
		wantID     string
		wantErr    bool
	}{
		"ColdStartWithPlaceholder": {
			parameters: map[string]any{"workspace_id": "g-abc12345", "service_account_id": "1", "service_account_token_id": "1"},
			wantID:     "g-abc12345,1,1",
		},
		"CreatedWithRealTokenID": {
			parameters: map[string]any{"workspace_id": "g-abc12345", "service_account_id": "1", "service_account_token_id": "7"},
			wantID:     "g-abc12345,1,7",
		},
		"MissingServiceAccountID": {
			parameters: map[string]any{"workspace_id": "g-abc12345", "service_account_token_id": "1"},
			wantErr:    true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := e.GetIDFn(context.Background(), "", tc.parameters, nil)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("GetIDFn() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("GetIDFn() error = %v, want nil", err)
			}
			if got != tc.wantID {
				t.Errorf("GetIDFn() = %q, want %q", got, tc.wantID)
			}
		})
	}
}

func TestGlueCatalogTableOptimizerExternalName(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_glue_catalog_table_optimizer"]
	tfState := map[string]any{
		"catalog_id":    "123456789012",
		"database_name": "example_db",
		"table_name":    "example_table",
		"type":          "retention",
	}

	cases := map[string]struct {
		tfState  map[string]any
		wantName string
		wantErr  bool
	}{
		"StateWithoutID": {
			tfState:  tfState,
			wantName: "123456789012,example_db,example_table,retention",
		},
		"MissingType": {
			tfState: map[string]any{"catalog_id": "123456789012", "database_name": "example_db", "table_name": "example_table"},
			wantErr: true,
		},
		"EmptyTableName": {
			tfState: map[string]any{"catalog_id": "123456789012", "database_name": "example_db", "table_name": "", "type": "retention"},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := e.GetExternalNameFn(tc.tfState)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("GetExternalNameFn() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
			}
			if got != tc.wantName {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.wantName)
			}
		})
	}

	t.Run("NoIDInState", func(t *testing.T) {
		id, err := e.GetIDFn(context.Background(), "123456789012,example_db,example_table,retention", tfState, nil)
		if err != nil {
			t.Fatalf("GetIDFn() error = %v, want nil", err)
		}
		if id != "" {
			t.Errorf("GetIDFn() = %q, want empty: the resource has no id attribute", id)
		}
	})
}

func TestLakeFormationOptInExternalName(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_lakeformation_opt_in"]
	principal := []any{map[string]any{"data_lake_principal_identifier": "arn:aws:iam::123456789012:role/example"}}
	state := func(resourceData map[string]any) map[string]any {
		return map[string]any{
			"principal":     principal,
			"resource_data": []any{resourceData},
		}
	}
	tfState := state(map[string]any{
		"database": []any{map[string]any{"catalog_id": "123456789012", "name": "example_db"}},
	})

	cases := map[string]struct {
		tfState  map[string]any
		wantName string
		wantErr  bool
	}{
		"Database": {
			tfState:  tfState,
			wantName: "arn:aws:iam::123456789012:role/example,database.catalog_id=123456789012,database.name=example_db",
		},
		"DataLocation": {
			tfState: state(map[string]any{
				"data_location": []any{map[string]any{"catalog_id": "123456789012", "resource_arn": "arn:aws:s3:::example-bucket"}},
			}),
			wantName: "arn:aws:iam::123456789012:role/example,data_location.catalog_id=123456789012,data_location.resource_arn=arn:aws:s3:::example-bucket",
		},
		"LFTagValuesSorted": {
			tfState: state(map[string]any{
				"lf_tag": []any{map[string]any{"catalog_id": "123456789012", "key": "team", "values": []any{"b", "a"}}},
			}),
			wantName: "arn:aws:iam::123456789012:role/example,lf_tag.catalog_id=123456789012,lf_tag.key=team,lf_tag.values=a|b",
		},
		"TableWildcard": {
			tfState: state(map[string]any{
				"table": []any{map[string]any{"catalog_id": "123456789012", "database_name": "example_db", "wildcard": true}},
			}),
			wantName: "arn:aws:iam::123456789012:role/example,table.catalog_id=123456789012,table.database_name=example_db,table.wildcard=true",
		},
		"MissingPrincipal": {
			tfState: map[string]any{
				"resource_data": []any{map[string]any{
					"database": []any{map[string]any{"catalog_id": "123456789012", "name": "example_db"}},
				}},
			},
			wantErr: true,
		},
		"EmptyResourceData": {
			tfState: map[string]any{"principal": principal, "resource_data": []any{}},
			wantErr: true,
		},
		"EmptyVariant": {
			tfState: state(map[string]any{"database": []any{}}),
			wantErr: true,
		},
		"UnlistedBlock": {
			tfState:  state(map[string]any{"rls_policy": []any{map[string]any{"catalog_id": "123456789012", "name": "p"}}}),
			wantName: "arn:aws:iam::123456789012:role/example,rls_policy.catalog_id=123456789012,rls_policy.name=p",
		},
		"EmptyPrincipalIdentifier": {
			tfState: map[string]any{
				"principal": []any{map[string]any{"data_lake_principal_identifier": ""}},
				"resource_data": []any{map[string]any{
					"database": []any{map[string]any{"catalog_id": "123456789012", "name": "example_db"}},
				}},
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := e.GetExternalNameFn(tc.tfState)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("GetExternalNameFn() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
			}
			if got != tc.wantName {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.wantName)
			}
		})
	}

	t.Run("NoIDInState", func(t *testing.T) {
		id, err := e.GetIDFn(context.Background(), "arn:aws:iam::123456789012:role/example,database.catalog_id=123456789012,database.name=example_db", tfState, nil)
		if err != nil {
			t.Fatalf("GetIDFn() error = %v, want nil", err)
		}
		if id != "" {
			t.Errorf("GetIDFn() = %q, want empty: the resource has no id attribute", id)
		}
	})
}

func TestLakeFormationOptInExternalNameObserveShape(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_lakeformation_opt_in"]
	principal := func() []any {
		return []any{map[string]any{"data_lake_principal_identifier": "arn:aws:iam::123456789012:role/example"}}
	}

	cases := map[string]struct {
		tfState  map[string]any
		wantName string
	}{
		"Database": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"database": []any{map[string]any{"catalog_id": "123456789012", "name": "example_db"}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,database.catalog_id=123456789012,database.name=example_db",
		},
		"DataLocation": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"data_location": []any{map[string]any{"catalog_id": "123456789012", "resource_arn": "arn:aws:s3:::example-bucket"}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,data_location.catalog_id=123456789012,data_location.resource_arn=arn:aws:s3:::example-bucket",
		},
		"LFTag": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"lf_tag": []any{map[string]any{"catalog_id": "123456789012", "key": "team", "values": []any{"b", "a"}}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,lf_tag.catalog_id=123456789012,lf_tag.key=team,lf_tag.values=a|b",
		},
		"TableWithColumns": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"table_with_columns": []any{map[string]any{
						"catalog_id":      "123456789012",
						"database_name":   "example_db",
						"name":            "example_table",
						"column_names":    []any{"b", "a"},
						"column_wildcard": []any{},
					}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,table_with_columns.catalog_id=123456789012,table_with_columns.column_names=a|b,table_with_columns.database_name=example_db,table_with_columns.name=example_table",
		},
		"Catalog": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"catalog": []any{map[string]any{"id": "123456789012"}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,catalog.id=123456789012",
		},
		"EmptyCatalog": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"catalog": []any{map[string]any{"id": nil}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,catalog",
		},
		"TableWithColumnsColumnWildcard": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"table_with_columns": []any{map[string]any{
						"catalog_id":      "123456789012",
						"database_name":   "example_db",
						"name":            "example_table",
						"column_wildcard": []any{map[string]any{"excluded_column_names": []any{}}},
					}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,table_with_columns.catalog_id=123456789012,table_with_columns.column_wildcard,table_with_columns.database_name=example_db,table_with_columns.name=example_table",
		},
		"DataCellsFilter": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"data_cells_filter": []any{map[string]any{"database_name": "example_db", "name": "f", "table_catalog_id": "123456789012", "table_name": "t"}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,data_cells_filter.database_name=example_db,data_cells_filter.name=f,data_cells_filter.table_catalog_id=123456789012,data_cells_filter.table_name=t",
		},
		"LFTagExpression": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"lf_tag_expression": []any{map[string]any{"catalog_id": "123456789012", "name": "e"}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,lf_tag_expression.catalog_id=123456789012,lf_tag_expression.name=e",
		},
		"LFTagPolicy": {
			tfState: map[string]any{
				"principal": principal(),
				"resource_data": []any{map[string]any{
					"lf_tag_policy": []any{map[string]any{"catalog_id": "123456789012", "resource_type": "DATABASE", "expression_name": "e", "expression": []any{"b", "a"}}},
				}},
			},
			wantName: "arn:aws:iam::123456789012:role/example,lf_tag_policy.catalog_id=123456789012,lf_tag_policy.expression=a|b,lf_tag_policy.expression_name=e,lf_tag_policy.resource_type=DATABASE",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, ok := tc.tfState["principal"].([]any); !ok {
				t.Fatalf("fixture principal is %T, want the list shape", tc.tfState["principal"])
			}
			for _, shape := range []string{"List", "Object"} {
				state := tc.tfState
				if shape == "Object" {
					state = lakeformationOptInObserveState(t, tc.tfState)
				}
				got, err := e.GetExternalNameFn(state)
				if err != nil {
					t.Fatalf("%s: GetExternalNameFn() error = %v, want nil", shape, err)
				}
				if got != tc.wantName {
					t.Errorf("%s: GetExternalNameFn() = %q, want %q", shape, got, tc.wantName)
				}
			}
		})
	}
}

func TestLakeFormationLFTagExternalName(t *testing.T) {
	e := TerraformPluginSDKExternalNameConfigs["aws_lakeformation_lf_tag"]

	cases := map[string]struct {
		catalogID string
		key       string
		id        string
	}{
		"Key": {
			catalogID: "123456789012",
			key:       "module",
			id:        "123456789012:module",
		},
		"KeyWithColon": {
			catalogID: "123456789012",
			key:       "env:prod",
			id:        "123456789012:env:prod",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			parameters := map[string]any{"catalog_id": tc.catalogID, "key": tc.key}
			id, err := e.GetIDFn(context.Background(), "ignored", parameters, nil)
			if err != nil {
				t.Fatalf("GetIDFn() error = %v, want nil", err)
			}
			if id != tc.id {
				t.Errorf("GetIDFn() = %q, want %q", id, tc.id)
			}
			got, err := e.GetExternalNameFn(map[string]any{"id": tc.id})
			if err != nil {
				t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
			}
			if got != tc.id {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.id)
			}
		})
	}
}

func TestLakeFormationDataCellsFilterExternalName(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_lakeformation_data_cells_filter"]

	cases := map[string]struct {
		parameters map[string]any
		id         string
	}{
		"Filter": {
			parameters: map[string]any{"table_data": []any{map[string]any{
				"database_name":    "sales",
				"name":             "eu_rows",
				"table_catalog_id": "123456789012",
				"table_name":       "orders",
			}}},
			id: "sales,eu_rows,123456789012,orders",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := e.GetIDFn(context.Background(), "ignored", tc.parameters, nil)
			if err != nil {
				t.Fatalf("GetIDFn() error = %v, want nil", err)
			}
			if id != tc.id {
				t.Errorf("GetIDFn() = %q, want %q", id, tc.id)
			}
			got, err := e.GetExternalNameFn(map[string]any{"id": tc.id})
			if err != nil {
				t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
			}
			if got != tc.id {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.id)
			}
		})
	}
}

func TestLakeFormationResourceLFTagExternalName(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_lakeformation_resource_lf_tag"]

	cases := map[string]struct {
		tfState map[string]any
		want    string
		wantErr bool
	}{
		"Placeholder": {tfState: map[string]any{"id": "0"}, want: "0"},
		"Created":     {tfState: map[string]any{"id": "2943107853"}, want: "2943107853"},
		"NoID":        {tfState: map[string]any{}, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := e.GetExternalNameFn(tc.tfState)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetExternalNameFn() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.want)
			}
		})
	}
}

func lakeformationOptInObserveState(t *testing.T, tfState map[string]any) map[string]any {
	t.Helper()
	r := ujconfig.DefaultResource("aws_lakeformation_opt_in", nil, nil, nil)
	r.AddSingletonListConversion("principal", "principal")
	r.AddSingletonListConversion("resource_data", "resourceData")
	r.AddSingletonListConversion("resource_data[*].catalog", "resourceData[*].catalog")
	r.AddSingletonListConversion("resource_data[*].data_cells_filter", "resourceData[*].dataCellsFilter")
	r.AddSingletonListConversion("resource_data[*].data_location", "resourceData[*].dataLocation")
	r.AddSingletonListConversion("resource_data[*].database", "resourceData[*].database")
	r.AddSingletonListConversion("resource_data[*].lf_tag", "resourceData[*].lfTag")
	r.AddSingletonListConversion("resource_data[*].lf_tag_expression", "resourceData[*].lfTagExpression")
	r.AddSingletonListConversion("resource_data[*].lf_tag_policy", "resourceData[*].lfTagPolicy")
	r.AddSingletonListConversion("resource_data[*].table", "resourceData[*].table")
	r.AddSingletonListConversion("resource_data[*].table_with_columns", "resourceData[*].tableWithColumns")
	r.AddSingletonListConversion("resource_data[*].table_with_columns[*].column_wildcard", "resourceData[*].tableWithColumns[*].columnWildcard")
	r.TerraformConversions = []ujconfig.TerraformConversion{ujconfig.NewTFSingletonConversion()}
	observed, err := r.ApplyTFConversions(tfState, ujconfig.FromTerraform)
	if err != nil {
		t.Fatalf("ApplyTFConversions() error = %v", err)
	}
	if _, ok := observed["principal"].(map[string]any); !ok {
		t.Fatalf("principal is %T after the conversion, want map[string]any", observed["principal"])
	}
	return observed
}

func TestLakeFormationLFTagExpressionExternalName(t *testing.T) {
	e := TerraformPluginFrameworkExternalNameConfigs["aws_lakeformation_lf_tag_expression"]

	t.Run("GetExternalNameFn", func(t *testing.T) {
		got, err := e.GetExternalNameFn(map[string]any{"name": "expr", "catalog_id": "123456789012"})
		if err != nil {
			t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
		}
		if want := "expr,123456789012"; got != want {
			t.Errorf("GetExternalNameFn() = %q, want %q", got, want)
		}
		if _, err := e.GetExternalNameFn(map[string]any{"name": "expr"}); err == nil {
			t.Errorf("GetExternalNameFn() error = nil, want error for missing catalog_id")
		}
	})

	t.Run("SetIdentifierArgumentFn", func(t *testing.T) {
		cases := map[string]struct {
			base         map[string]any
			externalName string
			want         map[string]any
		}{
			"FillsMissingKeys": {
				base:         map[string]any{},
				externalName: "expr,123456789012",
				want:         map[string]any{"name": "expr", "catalog_id": "123456789012"},
			},
			"KeepsSpecValues": {
				base:         map[string]any{"name": "keep"},
				externalName: "expr,123456789012",
				want:         map[string]any{"name": "keep", "catalog_id": "123456789012"},
			},
			"MalformedExternalName": {
				base:         map[string]any{},
				externalName: "expr",
				want:         map[string]any{},
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				e.SetIdentifierArgumentFn(tc.base, tc.externalName)
				if len(tc.base) != len(tc.want) {
					t.Fatalf("base = %v, want %v", tc.base, tc.want)
				}
				for k, v := range tc.want {
					if tc.base[k] != v {
						t.Errorf("base[%q] = %v, want %v", k, tc.base[k], v)
					}
				}
			})
		}
	})
}

func TestOpensearchAuthorizeVPCEndpointAccess(t *testing.T) {
	e := opensearchAuthorizeVPCEndpointAccess()

	t.Run("GetExternalNameFn", func(t *testing.T) {
		cases := map[string]struct {
			tfstate map[string]any
			want    string
			wantErr bool
		}{
			"Composite": {
				tfstate: map[string]any{"domain_name": "my-domain", "account": "123456789012"},
				want:    "my-domain,123456789012",
			},
			"MissingAccount": {
				tfstate: map[string]any{"domain_name": "my-domain"},
				wantErr: true,
			},
			"EmptyDomainName": {
				tfstate: map[string]any{"domain_name": "", "account": "123456789012"},
				wantErr: true,
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				got, err := e.GetExternalNameFn(tc.tfstate)
				if tc.wantErr {
					if err == nil {
						t.Fatalf("GetExternalNameFn() error = nil, want error")
					}
					return
				}
				if err != nil {
					t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
				}
				if got != tc.want {
					t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("SetIdentifierArgumentFn", func(t *testing.T) {
		cases := map[string]struct {
			base         map[string]any
			externalName string
			want         map[string]any
		}{
			"FillsMissingKeys": {
				base:         map[string]any{},
				externalName: "my-domain,123456789012",
				want:         map[string]any{"domain_name": "my-domain", "account": "123456789012"},
			},
			"KeepsSpecValues": {
				base:         map[string]any{"domain_name": "spec-domain"},
				externalName: "my-domain,123456789012",
				want:         map[string]any{"domain_name": "spec-domain", "account": "123456789012"},
			},
			"EmptyExternalName": {
				base:         map[string]any{},
				externalName: "",
				want:         map[string]any{},
			},
			"MalformedExternalName": {
				base:         map[string]any{},
				externalName: "my-domain",
				want:         map[string]any{},
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				e.SetIdentifierArgumentFn(tc.base, tc.externalName)
				if len(tc.base) != len(tc.want) {
					t.Fatalf("base = %v, want %v", tc.base, tc.want)
				}
				for k, v := range tc.want {
					if tc.base[k] != v {
						t.Errorf("base[%q] = %v, want %v", k, tc.base[k], v)
					}
				}
			})
		}
	})
}

// TestDBProxyEndpointExternalName checks the mapping against the Terraform ID,
// which is DBPROXYNAME/DBPROXYENDPOINTNAME (proxyEndpointCreateResourceID in
// internal/service/rds/proxy_endpoint.go).
func TestDBProxyEndpointExternalName(t *testing.T) {
	e := TerraformPluginSDKExternalNameConfigs["aws_db_proxy_endpoint"]

	cases := map[string]struct {
		proxyName    string
		externalName string
		id           string
	}{
		"DifferentNames": {
			proxyName:    "my-proxy",
			externalName: "my-proxy-reader",
			id:           "my-proxy/my-proxy-reader",
		},
		"SameNames": {
			proxyName:    "my-proxy",
			externalName: "my-proxy",
			id:           "my-proxy/my-proxy",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			parameters := map[string]any{"db_proxy_name": tc.proxyName}
			id, err := e.GetIDFn(context.Background(), tc.externalName, parameters, nil)
			if err != nil {
				t.Fatalf("GetIDFn() error = %v, want nil", err)
			}
			if id != tc.id {
				t.Errorf("GetIDFn() = %q, want %q", id, tc.id)
			}
			got, err := e.GetExternalNameFn(map[string]any{"id": tc.id})
			if err != nil {
				t.Fatalf("GetExternalNameFn() error = %v, want nil", err)
			}
			if got != tc.externalName {
				t.Errorf("GetExternalNameFn() = %q, want %q", got, tc.externalName)
			}
		})
	}
}

func TestSSOAdminCustomerManagedPolicyAttachmentGetIDFn(t *testing.T) {
	e := TerraformPluginSDKExternalNameConfigs["aws_ssoadmin_customer_managed_policy_attachment"]
	permissionSetARN := "arn:aws:sso:::permissionSet/ssoins-2938j0x8920sbj72/ps-80383020jr9302rk"
	instanceARN := "arn:aws:sso:::instance/ssoins-2938j0x8920sbj72"

	type args struct {
		reference map[string]any
	}
	type want struct {
		id string
	}
	cases := map[string]struct {
		reason string
		args   args
		want   want
	}{
		"PathUnset": {
			reason: "An unset path must render as the Terraform schema default, not as <no value>.",
			args: args{
				reference: map[string]any{"name": "TestPolicy"},
			},
			want: want{
				id: "TestPolicy,/," + permissionSetARN + "," + instanceARN,
			},
		},
		"PathDefault": {
			reason: "An explicit default path must render the same ID as an unset path.",
			args: args{
				reference: map[string]any{"name": "TestPolicy", "path": "/"},
			},
			want: want{
				id: "TestPolicy,/," + permissionSetARN + "," + instanceARN,
			},
		},
		"PathCustom": {
			reason: "A custom path must be kept in the ID.",
			args: args{
				reference: map[string]any{"name": "TestPolicy", "path": "/team/"},
			},
			want: want{
				id: "TestPolicy,/team/," + permissionSetARN + "," + instanceARN,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			parameters := map[string]any{
				"customer_managed_policy_reference": []any{tc.args.reference},
				"permission_set_arn":                permissionSetARN,
				"instance_arn":                      instanceARN,
			}
			id, err := e.GetIDFn(context.Background(), "", parameters, nil)
			if err != nil {
				t.Fatalf("\n%s\nGetIDFn(...): unexpected error: %v", tc.reason, err)
			}
			if diff := cmp.Diff(tc.want.id, id); diff != "" {
				t.Errorf("\n%s\nGetIDFn(...): -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}

func TestRouteGetIDFn(t *testing.T) {
	t.Parallel()
	ipv4Parameters := map[string]any{
		"route_table_id":         "rtb-0123456789abcdef0",
		"destination_cidr_block": "0.0.0.0/0",
	}
	cases := map[string]struct {
		externalName string
		parameters   map[string]any
		wantID       string
		wantErr      bool
	}{
		"CreatedRouteKeepsTerraformID": {
			externalName: "r-rtb-0123456789abcdef01080289494",
			parameters:   ipv4Parameters,
			wantID:       "r-rtb-0123456789abcdef01080289494",
		},
		"ImportedRouteKeepsImportID": {
			externalName: "rtb-0123456789abcdef0_0.0.0.0/0",
			parameters:   ipv4Parameters,
			wantID:       "rtb-0123456789abcdef0_0.0.0.0/0",
		},
		"NoExternalNameIPv4": {
			parameters: ipv4Parameters,
			wantID:     "rtb-0123456789abcdef0_0.0.0.0/0",
		},
		"NoExternalNameIPv6": {
			parameters: map[string]any{"route_table_id": "rtb-0123456789abcdef0", "destination_ipv6_cidr_block": "::/0"},
			wantID:     "rtb-0123456789abcdef0_::/0",
		},
		"NoExternalNamePrefixList": {
			parameters: map[string]any{"route_table_id": "rtb-0123456789abcdef0", "destination_prefix_list_id": "pl-0123456789abcdef0"},
			wantID:     "rtb-0123456789abcdef0_pl-0123456789abcdef0",
		},
		"NoExternalNameNoRouteTable": {
			parameters: map[string]any{"destination_cidr_block": "0.0.0.0/0"},
			wantErr:    true,
		},
		"NoExternalNameNoDestination": {
			parameters: map[string]any{"route_table_id": "rtb-0123456789abcdef0"},
			wantErr:    true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gotID, err := route().GetIDFn(context.Background(), tc.externalName, tc.parameters, nil)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("GetIDFn() = %q, want an error", gotID)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetIDFn() error = %v", err)
			}
			if gotID != tc.wantID {
				t.Errorf("GetIDFn() = %q, want %q", gotID, tc.wantID)
			}
		})
	}
}
