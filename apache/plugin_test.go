package apache

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/turbot/tailpipe-plugin-apache/tables/access_log"
	"github.com/turbot/tailpipe-plugin-sdk/plugin"
	"github.com/turbot/tailpipe-plugin-sdk/table"
)

// TestConformance runs the SDK's conformance checks that fit this plugin.
//
// It does not call plugin.Validate: that runs plugin.TestTables, which asserts the plugin registered a
// static table (one made with table.RegisterTable). This plugin has only a custom table
// (table.RegisterCustomTable), which the SDK keeps in a separate map that TestTables never reads, so
// TestTables fails for any plugin whose tables are all custom. TestCustomTables below checks the
// custom table in its place.
func TestConformance(t *testing.T) {
	p, err := NewPlugin()
	require.NoError(t, err)

	t.Run("TestIdentifier", func(t *testing.T) { plugin.TestIdentifier(t, p) })
	t.Run("TestDescribe", func(t *testing.T) { plugin.TestDescribe(t, p) })
	t.Run("TestSources", func(t *testing.T) { plugin.TestSources(t, p) })
}

// TestCustomTables checks what plugin.TestTables checks for static tables, for this plugin's custom
// table: it is registered, and its schema is valid.
func TestCustomTables(t *testing.T) {
	schemas, err := table.Factory.GetSchema()
	require.NoError(t, err)

	tableSchema, ok := schemas[access_log.AccessLogTableIdentifier]
	require.True(t, ok, "table %q is not registered", access_log.AccessLogTableIdentifier)
	assert.Regexp(t, "^[a-z]+(_[a-z0-9]+)*$", tableSchema.Name)
	assert.NoError(t, tableSchema.Validate())
}
