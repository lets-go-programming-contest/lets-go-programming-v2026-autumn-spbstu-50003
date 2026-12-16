package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/xmdnx/task-6/internal/db"
)

var errDatabase = errors.New("database unavailable")

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		get   func(db.DBService) ([]string, error)
		query string
		names []string
	}{
		{
			name:  "all names",
			get:   db.DBService.GetNames,
			query: "SELECT name FROM users",
			names: []string{"Ada", "Grace", "Ada"},
		},
		{
			name:  "distinct names",
			get:   db.DBService.GetUniqueNames,
			query: "SELECT DISTINCT name FROM users",
			names: []string{"Ada", "Grace"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			t.Run("with rows", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"})

				for _, name := range tc.names {
					rows.AddRow(name)
				}

				query.WillReturnRows(rows).RowsWillBeClosed()

				names, err := tc.get(service)
				require.NoError(t, err)
				require.Equal(t, tc.names, names)
			})

			t.Run("empty result", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"})
				query.WillReturnRows(rows).RowsWillBeClosed()

				names, err := tc.get(service)
				require.NoError(t, err)
				require.Empty(t, names)
			})

			t.Run("query error", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				query.WillReturnError(errDatabase)

				names, err := tc.get(service)
				require.ErrorIs(t, err, errDatabase)
				require.Nil(t, names)
			})

			t.Run("scan error", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow(nil)
				query.WillReturnRows(rows).RowsWillBeClosed()

				names, err := tc.get(service)
				require.ErrorContains(t, err, "rows scanning:")
				require.Nil(t, names)
			})

			t.Run("iteration error", func(t *testing.T) {
				t.Parallel()

				service, query := expectQuery(t, tc.query)
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Grace").RowError(1, errDatabase)
				query.WillReturnRows(rows).RowsWillBeClosed()

				names, err := tc.get(service)
				require.ErrorIs(t, err, errDatabase)
				require.ErrorContains(t, err, "rows error:")
				require.Nil(t, names)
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
