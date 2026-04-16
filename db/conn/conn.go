package conn

import (
	"context"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

func Connect(ctx context.Context) (*pgx.Conn, error) {
	c := strings.ToLower(os.Getenv("CONN"))
	return pgx.Connect(ctx, c)
}
