package resolver

import (
	"strings"
	"testing"
)

func vocabularyCatalog(t *testing.T, declarations string) *Catalog {
	t.Helper()
	doc := []byte(`
metadata: {id: ` + uriA + `}
spec:
  kinds: [{name: widget}]
  interfaceTypes: [{name: http, targetKind: widget}, {name: tcp, targetKind: widget}]
` + declarations + `
  schemas:
    - id: widget-http
      appliesToKind: widget
      appliesToInterfaceType: http
      schema: {type: object}
    - id: widget-tcp
      appliesToKind: widget
      appliesToInterfaceType: tcp
      schema: {type: object}
`)
	c, err := Merge(mustResolve(t, map[string][]byte{uriA: doc}, uriA))
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	return c
}

func TestValidateCondition_ValueOutsideFieldValues(t *testing.T) {
	c := vocabularyCatalog(t, `
  interfaceFields: [{name: mode, targetKind: widget, targetType: http}]
  fieldValues:
    - {field: interface.mode, targetKind: widget, targetType: http, values: [read, write]}
`)
	invalid, err := c.ValidateCondition(map[string]any{
		"kind": "widget",
		"interface": map[string]any{
			"type": "http",
			"mode": "delete",
		},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if invalid.Valid {
		t.Fatal("value outside fieldValues accepted")
	}
	if len(invalid.Errors) == 0 || !strings.Contains(invalid.Errors[0], "interface.mode") {
		t.Fatalf("expected error naming interface.mode, got %v", invalid.Errors)
	}

	valid, err := c.ValidateCondition(map[string]any{
		"kind": "widget",
		"interface": map[string]any{
			"type": "http",
			"mode": "read",
		},
	})
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("listed value rejected: %v", valid.Errors)
	}
}

func TestValidateCondition_FieldValuesWithoutTargetType(t *testing.T) {
	c := vocabularyCatalog(t, `
  interfaceFields: [{name: mode, targetKind: widget, targetType: http}]
  fieldValues:
    - {field: interface.mode, targetKind: widget, values: [read]}
`)
	invalid, err := c.ValidateCondition(map[string]any{
		"kind": "widget",
		"interface": map[string]any{
			"type": "http",
			"mode": "bogus",
		},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if invalid.Valid {
		t.Fatal("value outside fieldValues accepted when targetType is omitted")
	}
	if len(invalid.Errors) == 0 || !strings.Contains(invalid.Errors[0], "interface.mode") {
		t.Fatalf("expected error naming interface.mode, got %v", invalid.Errors)
	}

	valid, err := c.ValidateCondition(map[string]any{
		"kind": "widget",
		"interface": map[string]any{
			"type": "http",
			"mode": "read",
		},
	})
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("listed value rejected: %v", valid.Errors)
	}
}

func TestValidateCondition_FieldValuesWalkArrayPaths(t *testing.T) {
	c := vocabularyCatalog(t, `
  interfaceFields: [{name: operations, targetKind: widget, targetType: http}]
  fieldValues:
    - {field: 'interface.operations[].verb', targetKind: widget, targetType: http, values: [read, write]}
`)
	condition := func(verb string) map[string]any {
		return map[string]any{
			"kind": "widget",
			"interface": map[string]any{
				"type": "http",
				"operations": []any{
					map[string]any{"verb": "read"},
					map[string]any{"verb": verb},
				},
			},
		}
	}
	invalid, err := c.ValidateCondition(condition("delete"))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if invalid.Valid {
		t.Fatal("array element outside fieldValues accepted")
	}
	if len(invalid.Errors) == 0 || !strings.Contains(invalid.Errors[0], "interface.operations[1].verb") {
		t.Fatalf("expected error naming the array element, got %v", invalid.Errors)
	}

	valid, err := c.ValidateCondition(condition("write"))
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("listed array value rejected: %v", valid.Errors)
	}
}

func TestValidateCondition_FieldValuesWalkConditionFieldPaths(t *testing.T) {
	c := vocabularyCatalog(t, `
  conditionFields:
    - {name: settings, appliesToKinds: [widget], appliesToInterfaceTypes: [http]}
  fieldValues:
    - {field: 'settings.env[].property', targetKind: widget, targetType: http, values: [host, port]}
`)
	condition := func(property string) map[string]any {
		return map[string]any{
			"kind": "widget",
			"interface": map[string]any{
				"type": "http",
			},
			"settings": map[string]any{
				"env": []any{
					map[string]any{"property": "host"},
					map[string]any{"property": property},
				},
			},
		}
	}
	invalid, err := c.ValidateCondition(condition("region"))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if invalid.Valid {
		t.Fatal("condition field value outside fieldValues accepted")
	}
	if len(invalid.Errors) == 0 || !strings.Contains(invalid.Errors[0], "settings.env[1].property") {
		t.Fatalf("expected error naming the array element, got %v", invalid.Errors)
	}

	valid, err := c.ValidateCondition(condition("port"))
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("listed condition field value rejected: %v", valid.Errors)
	}
}

func TestValidateCondition_ConditionFieldMustBeDefinedForScope(t *testing.T) {
	c := vocabularyCatalog(t, `
  conditionFields:
    - {name: settings, appliesToKinds: [widget], appliesToInterfaceTypes: [http]}
`)
	undeclared, err := c.ValidateCondition(map[string]any{
		"kind":         "widget",
		"interface":    map[string]any{"type": "http"},
		"unknownField": true,
	})
	if err != nil {
		t.Fatalf("validate undeclared: %v", err)
	}
	if undeclared.Valid {
		t.Fatal("undeclared condition field accepted")
	}

	wrongScope, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "tcp"},
		"settings":  map[string]any{},
	})
	if err != nil {
		t.Fatalf("validate wrong scope: %v", err)
	}
	if wrongScope.Valid {
		t.Fatal("condition field accepted for another interface type")
	}

	valid, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "http"},
		"settings":  map[string]any{},
	})
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("declared condition field rejected: %v", valid.Errors)
	}
}

func TestValidateCondition_InterfaceFieldMustBeDefinedForScopeWhenDeclared(t *testing.T) {
	c := vocabularyCatalog(t, `
  interfaceFields: [{name: mode, targetKind: widget, targetType: http}]
`)
	wrongScope, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "tcp", "mode": "read"},
	})
	if err != nil {
		t.Fatalf("validate wrong scope: %v", err)
	}
	if wrongScope.Valid {
		t.Fatal("declared interface field accepted for another interface type")
	}

	valid, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "http", "mode": "read"},
	})
	if err != nil {
		t.Fatalf("validate valid: %v", err)
	}
	if !valid.Valid {
		t.Fatalf("declared interface field rejected: %v", valid.Errors)
	}

	// A field no extension declares is left to the schemas.
	passThrough, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "http", "note": "anything"},
	})
	if err != nil {
		t.Fatalf("validate schema-only field: %v", err)
	}
	if !passThrough.Valid {
		t.Fatalf("schema-only interface field rejected: %v", passThrough.Errors)
	}
}

func TestValidateCondition_FieldDefinedByTwoExtensionsIsRejected(t *testing.T) {
	other := "mem://other.yaml"
	docs := map[string][]byte{
		uriA: []byte(`
metadata: {id: ` + uriA + `}
spec:
  kinds: [{name: widget}]
  interfaceTypes: [{name: http, targetKind: widget}]
  conditionFields:
    - {name: settings, appliesToKinds: [widget]}
  schemas:
    - {id: first, appliesToKind: widget, appliesToInterfaceType: http, schema: {type: object}}
`),
		other: []byte(`
metadata: {id: ` + other + `}
spec:
  dependencies: [` + uriA + `]
  conditionFields:
    - {name: settings, appliesToKinds: [widget]}
`),
	}
	c, err := Merge(mustResolve(t, docs, other))
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	result, err := c.ValidateCondition(map[string]any{
		"kind":      "widget",
		"interface": map[string]any{"type": "http"},
		"settings":  map[string]any{},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if result.Valid {
		t.Fatal("condition field defined twice accepted")
	}
}
