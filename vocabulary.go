package resolver

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Fields the core condition model defines. Every other condition field belongs
// to an extension and must be declared for the condition's scope.
var (
	coreConditionFields = map[string]bool{
		"name":      true,
		"optional":  true,
		"kind":      true,
		"extension": true,
		"interface": true,
	}
	coreInterfaceFields = map[string]bool{"type": true}
)

func conditionFieldApplies(field ConditionFieldDef, kind, interfaceType string) bool {
	if !slices.Contains(field.AppliesToKinds, kind) {
		return false
	}
	return len(field.AppliesToInterfaceTypes) == 0 || slices.Contains(field.AppliesToInterfaceTypes, interfaceType)
}

func (c *Catalog) conditionFieldCount(kind, interfaceType, name string) int {
	count := 0
	for _, ext := range c.definitions {
		for _, field := range ext.Spec.ConditionFields {
			if field.Name == name && conditionFieldApplies(field, kind, interfaceType) {
				count++
			}
		}
	}
	return count
}

func (c *Catalog) interfaceFieldCount(kind, interfaceType, name string) int {
	count := 0
	for _, ext := range c.definitions {
		for _, field := range ext.Spec.InterfaceFields {
			if field.Name == name && field.TargetKind == kind && field.TargetType == interfaceType {
				count++
			}
		}
	}
	return count
}

func (c *Catalog) interfaceFieldDeclared(name string) bool {
	for _, ext := range c.definitions {
		for _, field := range ext.Spec.InterfaceFields {
			if field.Name == name {
				return true
			}
		}
	}
	return false
}

// fieldValueFields returns the field paths whose values extensions enumerate
// for the given kind and interface type.
func (c *Catalog) fieldValueFields(kind, interfaceType string) []string {
	var fields []string
	for _, ext := range c.definitions {
		for _, item := range ext.Spec.FieldValues {
			if item.TargetKind == kind && (item.TargetType == "" || item.TargetType == interfaceType) && !slices.Contains(fields, item.Field) {
				fields = append(fields, item.Field)
			}
		}
	}
	sort.Strings(fields)
	return fields
}

func (c *Catalog) fieldValueCount(field, kind, interfaceType, value string) int {
	count := 0
	for _, ext := range c.definitions {
		for _, item := range ext.Spec.FieldValues {
			if item.Field == field && item.TargetKind == kind && (item.TargetType == "" || item.TargetType == interfaceType) && slices.Contains(item.Values, value) {
				count++
			}
		}
	}
	return count
}

// vocabularyProblems applies the extension-defined vocabulary rules to a
// condition: custom condition fields and declared interface fields must resolve
// to exactly one definition for its scope, and enumerated values must be listed
// by exactly one extension.
func (c *Catalog) vocabularyProblems(condition map[string]any, kind, interfaceType string) []string {
	var problems []string
	for _, name := range sortedKeys(condition) {
		if coreConditionFields[name] {
			continue
		}
		if count := c.conditionFieldCount(kind, interfaceType, name); count != 1 {
			problems = append(problems, fmt.Sprintf(
				"condition field %q must be defined by exactly one extension for kind %q interface type %q (found %d)",
				name, kind, interfaceType, count,
			))
		}
	}

	iface, _ := condition["interface"].(map[string]any)
	for _, name := range sortedKeys(iface) {
		if coreInterfaceFields[name] || !c.interfaceFieldDeclared(name) {
			continue
		}
		if count := c.interfaceFieldCount(kind, interfaceType, name); count != 1 {
			problems = append(problems, fmt.Sprintf(
				"interface field %q must be defined by exactly one extension for kind %q interface type %q (found %d)",
				name, kind, interfaceType, count,
			))
		}
	}

	for _, field := range c.fieldValueFields(kind, interfaceType) {
		for _, found := range valuesAt(condition, field) {
			value, ok := found.value.(string)
			if !ok {
				continue
			}
			if count := c.fieldValueCount(field, kind, interfaceType, value); count != 1 {
				problems = append(problems, fmt.Sprintf(
					"field %q value %q must be listed by exactly one extension for kind %q interface type %q (found %d)",
					found.path, value, kind, interfaceType, count,
				))
			}
		}
	}
	return problems
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

type foundValue struct {
	path  string
	value any
}

// valuesAt returns every value a condition holds at a field path such as
// interface.engine, interface.operations[].method or
// configuration.alternatives[].env[].property. A segment ending in [] walks
// the elements of a list.
func valuesAt(root any, path string) []foundValue {
	found := []foundValue{{path: "", value: root}}
	for _, segment := range strings.Split(path, ".") {
		name, list := strings.CutSuffix(segment, "[]")
		var next []foundValue
		for _, current := range found {
			object, ok := current.value.(map[string]any)
			if !ok {
				continue
			}
			value, present := object[name]
			if !present {
				continue
			}
			here := current.path
			if here != "" {
				here += "."
			}
			here += name
			if !list {
				next = append(next, foundValue{path: here, value: value})
				continue
			}
			items, ok := value.([]any)
			if !ok {
				continue
			}
			for index, item := range items {
				next = append(next, foundValue{path: fmt.Sprintf("%s[%d]", here, index), value: item})
			}
		}
		found = next
	}
	return found
}
