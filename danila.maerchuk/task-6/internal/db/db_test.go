package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Winn-p/task-6/internal/db"
)

var errDatabase = errors.New("database unavailable")

func TestGetNames(t *testing.T) {
	t.Parallel()

	runStringQueryTests(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Alice", "Bob", "Alice"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runStringQueryTests(
		t,
		db.DBService.GetUniqueNames,
		"SELECT DISTINCT name FROM users",
		[]string{"Alice", "Bob"},
	)
}

func runStringQueryTests(
	t *testing.T,
	call func(db.DBService) ([]string, error),
	query string,
	values []string,
) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		service, expectedQuery := expectQuery(t, query)
		rows := sqlmock.NewRows([]string{"name"})

		for _, v := range values {
			rows.AddRow(v)
		}

		expectedQuery.WillReturnRows(rows).RowsWillBeClosed()

		got, err := call(service)
		require.NoError(t, err)
		require.Equal(t, values, got)
	})

	t.Run("empty rows", func(t *testing.T) {
		t.Parallel()

		service, expectedQuery := expectQuery(t, query)
		rows := sqlmock.NewRows([]string{"name"})
		expectedQuery.WillReturnRows(rows).RowsWillBeClosed()

		got, err := call(service)
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		service, expectedQuery := expectQuery(t, query)
		expectedQuery.WillReturnError(errDatabase)

		got, err := call(service)
		require.ErrorIs(t, err, errDatabase)
		require.Nil(t, got)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		service, expectedQuery := expectQuery(t, query)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow(nil)
		expectedQuery.WillReturnRows(rows).RowsWillBeClosed()

		got, err := call(service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, got)
	})

	t.Run("rows err", func(t *testing.T) {
		t.Parallel()

		service, expectedQuery := expectQuery(t, query)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, errDatabase)
		expectedQuery.WillReturnRows(rows).RowsWillBeClosed()

		got, err := call(service)
		require.ErrorIs(t, err, errDatabase)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, got)
	})
}

func expectQuery(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, database.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(database), mock.ExpectQuery(query)
}
