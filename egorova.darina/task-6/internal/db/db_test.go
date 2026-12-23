package db_test

import (
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"test6/internal/db"
)

var (
	errBoom = errors.New("boom")
	errIter = errors.New("iteration failed")
)

// пустой regexp совпадает с любым SQL-запросом — не завязываемся на
// точный текст запроса в канонической реализации
const query = "."

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		queryErr error
		rowsErr  error
		want     []string
	}{
		{
			name: "success",
			want: []string{"wlan0", "eth0"},
		},
		{
			name:     "query error",
			queryErr: errBoom,
		},
		{
			name:    "rows iteration error",
			rowsErr: errIter,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer sqlDB.Close()

			sqlRows := mock.NewRows([]string{"name"})

			for _, n := range tc.want {
				sqlRows.AddRow(n)
			}

			if tc.rowsErr != nil {
				sqlRows.AddRow("broken")
				sqlRows.RowError(len(tc.want), tc.rowsErr)
			}

			expectation := mock.ExpectQuery(query)

			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(sqlRows)
			}

			got, err := db.GetNames(sqlDB)

			switch {
			case tc.queryErr != nil:
				require.ErrorIs(t, err, tc.queryErr)
			case tc.rowsErr != nil:
				require.ErrorIs(t, err, tc.rowsErr)
			default:
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		queryErr error
		rowsErr  error
		want     []string
	}{
		{
			name: "success",
			want: []string{"wlan0", "eth0"},
		},
		{
			name:     "query error",
			queryErr: errBoom,
		},
		{
			name:    "rows iteration error",
			rowsErr: errIter,
		},
	}

	for _, tc := range testCases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer sqlDB.Close()

			sqlRows := mock.NewRows([]string{"name"})

			for _, n := range tc.want {
				sqlRows.AddRow(n)
			}

			if tc.rowsErr != nil {
				sqlRows.AddRow("broken")
				sqlRows.RowError(len(tc.want), tc.rowsErr)
			}

			expectation := mock.ExpectQuery(query)

			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(sqlRows)
			}

			got, err := db.GetUniqueNames(sqlDB)

			switch {
			case tc.queryErr != nil:
				require.ErrorIs(t, err, tc.queryErr)
			case tc.rowsErr != nil:
				require.ErrorIs(t, err, tc.rowsErr)
			default:
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}
		})
	}
}
