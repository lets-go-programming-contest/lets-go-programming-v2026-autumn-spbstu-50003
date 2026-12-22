package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"valentina.fomina/task-6/internal/db"
)

var (
	errQueryExec = errors.New("sql query execution failed")
	errRowsScan  = errors.New("sql rows iteration failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	const sqlQuery = "SELECT name FROM users"

	scenarios := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		want    []string
		wantErr error
		anyErr  bool
	}{
		{
			name: "valid_result",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Artem").
					AddRow("Ksenia").
					AddRow("Pavel")
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    []string{"Artem", "Ksenia", "Pavel"},
			wantErr: nil,
			anyErr:  false,
		},
		{
			name: "query_failure",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(sqlQuery).WillReturnError(errQueryExec)
			},
			want:    nil,
			wantErr: errQueryExec,
			anyErr:  true,
		},
		{
			name: "scan_failure",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: nil,
			anyErr:  true,
		},
		{
			name: "iteration_failure",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Artem").
					RowError(0, errRowsScan)
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: errRowsScan,
			anyErr:  true,
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer sqlDB.Close()

			sc.setup(mock)

			service := db.New(sqlDB)
			got, err := service.GetNames()

			if sc.anyErr {
				require.Error(t, err)

				if sc.wantErr != nil {
					require.ErrorIs(t, err, sc.wantErr)
				}

				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, sc.want, got)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const sqlQuery = "SELECT DISTINCT name FROM users"

	scenarios := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		want    []string
		wantErr error
		anyErr  bool
	}{
		{
			name: "valid_result",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Daria").
					AddRow("Igor")
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    []string{"Daria", "Igor"},
			wantErr: nil,
			anyErr:  false,
		},
		{
			name: "query_failure",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(sqlQuery).WillReturnError(errQueryExec)
			},
			want:    nil,
			wantErr: errQueryExec,
			anyErr:  true,
		},
		{
			name: "scan_failure",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: nil,
			anyErr:  true,
		},
		{
			name: "iteration_failure",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Daria").
					RowError(0, errRowsScan)
				mock.ExpectQuery(sqlQuery).WillReturnRows(rows)
			},
			want:    nil,
			wantErr: errRowsScan,
			anyErr:  true,
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer sqlDB.Close()

			sc.setup(mock)

			service := db.New(sqlDB)
			got, err := service.GetUniqueNames()

			if sc.anyErr {
				require.Error(t, err)

				if sc.wantErr != nil {
					require.ErrorIs(t, err, sc.wantErr)
				}

				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, sc.want, got)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
