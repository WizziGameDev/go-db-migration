package go_db_migration

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestDBCon(t *testing.T) {
	connection := GetConnection()

	assert.NotNil(t, connection)
}
