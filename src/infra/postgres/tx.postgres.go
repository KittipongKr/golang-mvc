package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX คือสิ่งที่ repository ใช้รัน SQL
// ทั้ง pool ปกติ (*pgxpool.Pool) และ transaction (pgx.Tx) ใช้แทนกันได้
// ฟังก์ชันใน repository จึงใช้ซ้ำได้ทั้งในและนอก transaction
// service ไม่ต้องเรียกเมธอดเหล่านี้เอง แค่ส่ง DBTX ต่อให้ repository
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var (
	_ DBTX = (*pgxpool.Pool)(nil)
	_ DBTX = (pgx.Tx)(nil)
)

// DB คืน DBTX สำหรับใช้นอก transaction (ตอนเริ่มระบบ ต้อง Connect สำเร็จก่อน)
func DB() DBTX {
	return Pool
}

// WithTx รัน fn ใน transaction เดียว
// fn คืน error → rollback ทั้งหมด, คืน nil → commit
func WithTx(ctx context.Context, fn func(ctx context.Context, db DBTX) error) error {
	if Pool == nil {
		return errors.New("postgres is not connected")
	}

	tx, err := Pool.Begin(ctx)
	if err != nil {
		return err
	}
	// Rollback หลัง Commit สำเร็จจะไม่ทำอะไร (คืน pgx.ErrTxClosed) จึงเรียกซ้ำได้ปลอดภัย และครอบคลุมกรณี panic
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(ctx, tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
