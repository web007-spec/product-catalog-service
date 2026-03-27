package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/web007-spec/product-catalog-service/internal/app/product/domain"
)

func TestChangeTracker_MarkDirtyAndCheck(t *testing.T) {
	ct := domain.NewChangeTracker()

	assert.False(t, ct.HasChanges())
	assert.False(t, ct.Dirty("name"))

	ct.MarkDirty("name")
	assert.True(t, ct.HasChanges())
	assert.True(t, ct.Dirty("name"))
	assert.False(t, ct.Dirty("category"))
}

func TestChangeTracker_DirtyFields(t *testing.T) {
	ct := domain.NewChangeTracker()
	ct.MarkDirty("name")
	ct.MarkDirty("category")

	fields := ct.DirtyFields()
	assert.Len(t, fields, 2)
	assert.Contains(t, fields, "name")
	assert.Contains(t, fields, "category")
}

func TestChangeTracker_NoDuplicates(t *testing.T) {
	ct := domain.NewChangeTracker()
	ct.MarkDirty("name")
	ct.MarkDirty("name")
	ct.MarkDirty("name")

	fields := ct.DirtyFields()
	assert.Len(t, fields, 1)
}
