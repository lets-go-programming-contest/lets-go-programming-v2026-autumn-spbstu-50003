package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/winkttt/task-6/internal/db"
)

const (
	nameColumn = "name"
	firstName  = "Alice"
	secondName = "Maria"
)

var (
	errDatabaseUnavailable = errors.New("database unavailable")
	errReadRow             = errors.New("cannot read row")
)

type databaseFixture struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func createDatabase(t *testing.T) databaseFixture {
	t.Helper()

	conn, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()

		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return databaseFixture{
		service: db.New(conn),
		mock:    mock,
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkNames(
		t,
		"SELECT name FROM users",
		db.DBService.GetNames,
		[]string{firstName, secondName, firstName},
	)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	checkNames(
		t,
		"SELECT DISTINCT name FROM users",
		db.DBService.GetUniqueNames,
		[]string{firstName, secondName},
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
		t.Parallel()

		fixture := createDatabase(t)
		rows := sqlmock.NewRows([]string{nameColumn})

		for _, name := range expected {
			rows.AddRow(name)
		}

		fixture.mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := method(fixture.service)

		require.NoError(t, err)
		require.Equal(t, expected, result)
	})

	t.Run("empty_result", func(t *testing.T) {
		t.Parallel()

		fixture := createDatabase(t)
		rows := sqlmock.NewRows([]string{nameColumn})

		fixture.mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(fixture.service)

		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("query_error", func(t *testing.T) {
		t.Parallel()

		fixture := createDatabase(t)

		fixture.mock.ExpectQuery(query).
			WillReturnError(errDatabaseUnavailable)

		result, err := method(fixture.service)

		require.ErrorIs(t, err, errDatabaseUnavailable)
		require.ErrorContains(t, err, "db query")
		require.Nil(t, result)
	})

	t.Run("scan_error", func(t *testing.T) {
		t.Parallel()

		fixture := createDatabase(t)
		rows := sqlmock.NewRows([]string{nameColumn}).
			AddRow(nil)

		fixture.mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(fixture.service)

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, result)
	})

	t.Run("row_error", func(t *testing.T) {
		t.Parallel()

		fixture := createDatabase(t)

		rows := sqlmock.NewRows([]string{nameColumn}).
			AddRow(firstName).
			AddRow(secondName).
			RowError(1, errReadRow)

		fixture.mock.ExpectQuery(query).WillReturnRows(rows)

		result, err := method(fixture.service)

		require.ErrorIs(t, err, errReadRow)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, result)
	})
}
