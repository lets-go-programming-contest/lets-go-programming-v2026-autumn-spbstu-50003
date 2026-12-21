package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Winn-p/task-6/internal/db"
)

var errDatabase = errors.New("database unavailable")

func TestDBService(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		call   func(db.DBService) ([]string, error)
		query  string
		values []string
	}{
		{
			name:   "GetNames",
			call:   db.DBService.GetNames,
			query:  "SELECT name FROM users",
			values: []string{"Alice", "Bob", "Alice"},
		},
		{
			name:   "GetUniqueNames",
			call:   db.DBService.GetUniqueNames,
			query:  "SELECT DISTINCT name FROM users",
			values: []string{"Alice", "Bob"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			t.Run("success", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"})

				for _, v := range tc.values {
					rows.AddRow(v)
				}

				query.WillReturnRows(rows).RowsWillBeClosed()

				got, err := tc.call(service)
				require.NoError(t, err)
				require.Equal(t, tc.values, got)
			})

			t.Run("empty rows", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"})
				query.WillReturnRows(rows).RowsWillBeClosed()

				got, err := tc.call(service)
				require.NoError(t, err)
				require.Empty(t, got)
			})

			t.Run("query error", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				query.WillReturnError(errDatabase)

				got, err := tc.call(service)
				require.ErrorIs(t, err, errDatabase)
				require.Nil(t, got)
			})

			t.Run("scan error", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow(nil)
				query.WillReturnRows(rows).RowsWillBeClosed()

				got, err := tc.call(service)
				require.ErrorContains(t, err, "rows scanning:")
				require.Nil(t, got)
			})

			t.Run("rows err", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob").
					RowError(1, errDatabase)
				query.WillReturnRows(rows).RowsWillBeClosed()

				got, err := tc.call(service)
				require.ErrorIs(t, err, errDatabase)
				require.ErrorContains(t, err, "rows error:")
				require.Nil(t, got)
			})
		})
	}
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
