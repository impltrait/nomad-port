package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nomad-port/api/internal/config"
)

// Pools 封装读写分离连接池，默认兼容 PgBouncer Transaction Pooling
type Pools struct {
	Writer *pgxpool.Pool
	Reader *pgxpool.Pool
}

func NewPools(ctx context.Context, cfg *config.Config) (*Pools, error) {
	writerCfg, err := buildPoolConfig(cfg.DBWriterDSN, cfg)
	if err != nil {
		return nil, fmt.Errorf("parse writer dsn: %w", err)
	}
	writer, err := pgxpool.NewWithConfig(ctx, writerCfg)
	if err != nil {
		return nil, fmt.Errorf("connect writer pool: %w", err)
	}

	readerCfg, err := buildPoolConfig(cfg.DBReaderDSN, cfg)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("parse reader dsn: %w", err)
	}
	reader, err := pgxpool.NewWithConfig(ctx, readerCfg)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("connect reader pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := writer.Ping(pingCtx); err != nil {
		writer.Close()
		reader.Close()
		return nil, fmt.Errorf("ping writer: %w", err)
	}
	if err := reader.Ping(pingCtx); err != nil {
		writer.Close()
		reader.Close()
		return nil, fmt.Errorf("ping reader: %w", err)
	}

	return &Pools{Writer: writer, Reader: reader}, nil
}

func buildPoolConfig(dsn string, cfg *config.Config) (*pgxpool.Config, error) {
	pc, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	pc.MaxConns = cfg.DBMaxConns
	pc.MinConns = cfg.DBMinConns
	pc.MaxConnLifetime = 30 * time.Minute
	pc.MaxConnIdleTime = 5 * time.Minute
	pc.HealthCheckPeriod = 30 * time.Second

	// 兼容 PgBouncer Transaction Pooling 模式，避免跨事务复用命名 Prepared Statement
	switch cfg.DBExecMode {
	case "simple_protocol":
		pc.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	case "cache_statement":
		pc.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	default:
		pc.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe
	}
	return pc, nil
}

func (p *Pools) Close() {
	if p == nil {
		return
	}
	if p.Reader != nil {
		p.Reader.Close()
	}
	if p.Writer != nil {
		p.Writer.Close()
	}
}

func (p *Pools) Ping(ctx context.Context) error {
	if err := p.Writer.Ping(ctx); err != nil {
		return err
	}
	return p.Reader.Ping(ctx)
}
