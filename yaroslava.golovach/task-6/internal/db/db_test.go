package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"yaroslava.golovach/task-6/internal/db"
)

func TestNewDBService(t *testing.T) {
	sqlDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	svc := db.New(sqlDB)
	require.Equal(t, sqlDB, svc.DB)
}

func TestDBService_GetNames_Success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Alice").
		AddRow("Bob").
		AddRow("Alice")

	mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Alice", "Bob", "Alice"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetNames_Empty(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rows := sqlmock.NewRows([]string{"name"})
	mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetNames_QueryError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	expectedErr := errors.New("connection refused")
	mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnError(expectedErr)

	svc := db.New(sqlDB)
	names, err := svc.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetNames_ScanError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
	mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetNames_RowsError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rowsErr := errors.New("rows iteration failed")
	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Alice").
		RowError(0, rowsErr)

	mock.ExpectQuery(`^SELECT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetNames()

	require.ErrorIs(t, err, rowsErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetUniqueNames_Success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Alice").
		AddRow("Bob")

	mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Alice", "Bob"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetUniqueNames_QueryError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	expectedErr := errors.New("query failed")
	mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnError(expectedErr)

	svc := db.New(sqlDB)
	names, err := svc.GetUniqueNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetUniqueNames_ScanError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rows := sqlmock.NewRows([]string{"name"}).AddRow(sql.NullString{Valid: false})
	mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetUniqueNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDBService_GetUniqueNames_RowsError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	rowsErr := errors.New("cursor broken")
	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Alice").
		RowError(0, rowsErr)

	mock.ExpectQuery(`^SELECT DISTINCT name FROM users$`).WillReturnRows(rows)

	svc := db.New(sqlDB)
	names, err := svc.GetUniqueNames()

	require.ErrorIs(t, err, rowsErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}
