package db_test

import (
	"errors"
	"testing"

	"task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func createDatabase(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	conn, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		defer conn.Close()
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock
}

func TestGetNames(t *testing.T) {
	checkNames(
		t,
		"SELECT name FROM users",
		db.DBService.GetNames,
		[]string{"Alice", "Maria", "Alice"},
	)
}

func TestGetUniqueNames(t *testing.T) {
	checkNames(
		t,
		"SELECT DISTINCT name FROM users",
		db.DBService.GetUniqueNames,
		[]string{"Alice", "Maria"},
	)
}

func checkNames(
	t *testing.T,
	query string,
	method func(db.DBService) ([]string, error),
	expected []string,
) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		service, mock := createDatabase(t)

		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range expected {
			rows.AddRow(name)
		}

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := method(service)

		require.NoError(t, err)
		require.Equal(t, expected, result)
	})

	t.Run("empty_result", func(t *testing.T) {
		service, mock := createDatabase(t)

		rows := sqlmock.NewRows([]string{"name"})

		mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(service)

		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("query_error", func(t *testing.T) {
		service, mock := createDatabase(t)

		dbErr := errors.New("database unavailable")

		mock.ExpectQuery(query).WillReturnError(dbErr)

		result, err := method(service)

		require.ErrorIs(t, err, dbErr)
		require.ErrorContains(t, err, "db query")
		require.Nil(t, result)
	})

	t.Run("scan_error", func(t *testing.T) {
		service, mock := createDatabase(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow(nil)

		mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(service)

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, result)
	})

	t.Run("row_error", func(t *testing.T) {
		service, mock := createDatabase(t)

		rowErr := errors.New("cannot read row")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Maria").
			RowError(1, rowErr)

		mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(service)

		require.ErrorIs(t, err, rowErr)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, result)
	})
}
