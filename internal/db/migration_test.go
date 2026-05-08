package db

import (
	"sync"
	"testing"

	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"gorm.io/gorm/schema"
)

func parseDummyEntitySchema(t *testing.T) *schema.Schema {
	t.Helper()
	s, err := schema.Parse(&models.DummyEntity{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("failed to parse model schema: %v", err)
	}
	return s
}

func TestDummyEntityMigrationContractNotNullFields(t *testing.T) {
	s := parseDummyEntitySchema(t)

	requiredNotNull := []string{
		"project_id",
		"title",
		"description",
		"start_date",
		"related_entity_ids",
		"created_at",
		"updated_at",
	}

	for _, column := range requiredNotNull {
		field := s.LookUpField(column)
		if field == nil {
			t.Fatalf("expected schema field %q to exist", column)
		}
		if !field.NotNull {
			t.Fatalf("expected schema field %q to be NOT NULL", column)
		}
	}
}

func TestDummyEntityMigrationContractDefaultTextFields(t *testing.T) {
	s := parseDummyEntitySchema(t)

	for _, column := range []string{"description", "related_entity_ids"} {
		field := s.LookUpField(column)
		if field == nil {
			t.Fatalf("expected schema field %q to exist", column)
		}
		if !field.HasDefaultValue {
			t.Fatalf("expected schema field %q to have a default value", column)
		}
	}
}
