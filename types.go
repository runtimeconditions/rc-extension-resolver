package resolver

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type ExtensionDefinition struct {
	APIVersion string            `yaml:"apiVersion" json:"apiVersion"`
	Kind       string            `yaml:"kind" json:"kind"`
	Metadata   ExtensionMetadata `yaml:"metadata" json:"metadata"`
	Spec       ExtensionSpec     `yaml:"spec" json:"spec"`

	// Location is where the resolver retrieved this definition from. It is not
	// part of the document. It identifies one definition reached under several
	// references, such as <url>:<version> and the full file URL.
	Location string `yaml:"-" json:"-"`
}

type ExtensionMetadata struct {
	ID      string `yaml:"id" json:"id"`
	Version string `yaml:"version,omitempty" json:"version,omitempty"`
}

func (metadata *ExtensionMetadata) UnmarshalYAML(node *yaml.Node) error {
	var decoded struct {
		ID      string    `yaml:"id"`
		Version yaml.Node `yaml:"version"`
	}
	if err := node.Decode(&decoded); err != nil {
		return err
	}
	version := &decoded.Version
	for version.Kind == yaml.AliasNode {
		version = version.Alias
	}
	if version.Kind != 0 && (version.Tag != "!!str" || version.Value == "") {
		return fmt.Errorf("metadata.version must be a non-empty string when present")
	}
	*metadata = ExtensionMetadata{ID: decoded.ID, Version: version.Value}
	return nil
}

type ExtensionSpec struct {
	Dependencies []string `yaml:"dependencies" json:"dependencies"`

	Kinds           []KindDef           `yaml:"kinds" json:"kinds"`
	InterfaceTypes  []InterfaceTypeDef  `yaml:"interfaceTypes" json:"interfaceTypes"`
	ConditionFields []ConditionFieldDef `yaml:"conditionFields" json:"conditionFields"`
	InterfaceFields []InterfaceFieldDef `yaml:"interfaceFields" json:"interfaceFields"`
	FieldValues     []FieldValueDef     `yaml:"fieldValues" json:"fieldValues"`
	Schemas         []SchemaDef         `yaml:"schemas" json:"schemas"`
}

type KindDef struct {
	Name string `yaml:"name" json:"name"`
}

type InterfaceTypeDef struct {
	Name       string `yaml:"name" json:"name"`
	TargetKind string `yaml:"targetKind" json:"targetKind"`
}

type ConditionFieldDef struct {
	Name                    string   `yaml:"name" json:"name"`
	AppliesToKinds          []string `yaml:"appliesToKinds" json:"appliesToKinds"`
	AppliesToInterfaceTypes []string `yaml:"appliesToInterfaceTypes" json:"appliesToInterfaceTypes"`
}

type InterfaceFieldDef struct {
	Name       string `yaml:"name" json:"name"`
	TargetKind string `yaml:"targetKind" json:"targetKind"`
	TargetType string `yaml:"targetType" json:"targetType"`
}

type FieldValueDef struct {
	Field      string   `yaml:"field" json:"field"`
	TargetKind string   `yaml:"targetKind" json:"targetKind"`
	TargetType string   `yaml:"targetType" json:"targetType"`
	Values     []string `yaml:"values" json:"values"`
}

type SchemaDef struct {
	ID                     string         `yaml:"id" json:"id"`
	AppliesToKind          string         `yaml:"appliesToKind" json:"appliesToKind"`
	AppliesToInterfaceType string         `yaml:"appliesToInterfaceType" json:"appliesToInterfaceType"`
	Description            string         `yaml:"description" json:"description"`
	Schema                 map[string]any `yaml:"schema" json:"schema"`
}
