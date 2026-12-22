package session

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

// Mocks con testify/mock de las dependencias de Manager. Complementan a
// memStore (session_test.go): memStore prueba el comportamiento con estado
// real; los mocks verifican interacciones exactas (qué se llamó, con qué
// argumentos y qué NO se llamó) y permiten simular fallos de la base.

type MockStore struct{ mock.Mock }

func (m *MockStore) Insert(ctx context.Context, t Token) error {
	return m.Called(ctx, t).Error(0)
}

func (m *MockStore) RevokeByHash(ctx context.Context, hash []byte, at time.Time) error {
	return m.Called(ctx, hash, at).Error(0)
}

func (m *MockStore) FamilyActive(ctx context.Context, familyID string, at time.Time) (bool, error) {
	args := m.Called(ctx, familyID, at)
	return args.Bool(0), args.Error(1)
}

func (m *MockStore) RevokeUser(ctx context.Context, userID, exceptFamily string, at time.Time) (int64, error) {
	args := m.Called(ctx, userID, exceptFamily, at)
	return args.Get(0).(int64), args.Error(1)
}

// InTx registra la llamada y, si el mock no devuelve error, ejecuta fn con el
// Tx configurado (segundo valor de Return), como haría una transacción real.
func (m *MockStore) InTx(ctx context.Context, fn func(Tx) error) error {
	args := m.Called(ctx)
	if err := args.Error(0); err != nil {
		return err
	}
	return fn(args.Get(1).(Tx))
}

type MockTx struct{ mock.Mock }

func (m *MockTx) LockByHash(ctx context.Context, hash []byte) (Token, error) {
	args := m.Called(ctx, hash)
	return args.Get(0).(Token), args.Error(1)
}

func (m *MockTx) MarkUsed(ctx context.Context, id string, at time.Time) error {
	return m.Called(ctx, id, at).Error(0)
}

func (m *MockTx) Insert(ctx context.Context, t Token) error {
	return m.Called(ctx, t).Error(0)
}

func (m *MockTx) RevokeFamily(ctx context.Context, familyID string, at time.Time) error {
	return m.Called(ctx, familyID, at).Error(0)
}

var (
	_ Store = (*MockStore)(nil)
	_ Tx    = (*MockTx)(nil)
)
