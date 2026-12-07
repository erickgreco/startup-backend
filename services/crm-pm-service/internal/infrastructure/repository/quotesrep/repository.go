package quotesrep

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/pgerr"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	quoteQueryDuration = time.Second * 5
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *sqlgen.Queries
}

func NewQuotesRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: sqlgen.New(pool),
	}
}

// ** Create asume que solo se esta creando un draft por lo que deja fuera los campos
// ** sentAt, acceptedAt, rejectedAt
func (r *Repository) CreateQuote(ctx context.Context, quote *quotesmod.Quote) (*quotesmod.Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, quoteQueryDuration)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: create quote: begin transaction: %w", pgerr.Translate(err))
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Rollback after Commit returns pgx.TxClosed; expected

	quoteRow, itemRows, err := insertQuote(ctx, r.queries.WithTx(tx), quote)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: create quote: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("quotes repo: create quote: commit transaction: %w", pgerr.Translate(err))
	}

	return genToQuoteDomain(quoteRow, itemRows), nil
}

// ** Crea el quote y marca el lead como quoted en la misma transaccion.
// ** Solo un lead en new se puede cotizar: si no lo esta no se crea nada (ErrLeadNotQuotable)
func (r *Repository) CreateQuoteForLead(ctx context.Context, quote *quotesmod.Quote) (*quotesmod.Quote, error) {
	if quote.LeadID == nil {
		return nil, fmt.Errorf("quotes repo: create quote for lead: missing lead id: %w", domain.ErrInternal)
	}

	ctx, cancel := context.WithTimeout(ctx, quoteQueryDuration)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: create quote for lead: begin transaction: %w", pgerr.Translate(err))
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Rollback after Commit returns pgx.TxClosed; expected

	qtx := r.queries.WithTx(tx)

	// * El UPDATE bloquea la fila del lead: dos requests simultaneos no pueden cotizarlo ambos
	affected, err := qtx.MarkLeadQuoted(ctx, *quote.LeadID)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: create quote for lead: mark lead quoted: %w", pgerr.Translate(err))
	}

	if affected == 0 {
		return nil, fmt.Errorf("quotes repo: create quote for lead: mark lead quoted: %w", domain.ErrLeadNotQuotable)
	}

	quoteRow, itemRows, err := insertQuote(ctx, qtx, quote)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: create quote for lead: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("quotes repo: create quote for lead: commit transaction: %w", pgerr.Translate(err))
	}

	return genToQuoteDomain(quoteRow, itemRows), nil
}

func (r *Repository) GetQuoteByID(ctx context.Context, id uuid.UUID) (*quotesmod.Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, quoteQueryDuration)
	defer cancel()

	quoteRow, err := r.queries.GetQuoteByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: get quote by id: %w", pgerr.TranslateOne(err, domain.ErrQuoteNotFound))
	}

	itemRows, err := r.queries.ListQuoteItemsByQuoteID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: get quote by id: list items: %w", pgerr.Translate(err))
	}

	return genToQuoteDomain(quoteRow, itemRows), nil
}

func (r *Repository) UpdateQuote(ctx context.Context, quote *quotesmod.Quote) (*quotesmod.Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, quoteQueryDuration)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: update quote: begin transaction: %w", pgerr.Translate(err))
	}
	defer tx.Rollback(ctx) //nolint:errcheck // Rollback after Commit returns pgx.TxClosed; expected

	qtx := r.queries.WithTx(tx)

	quoteRow, err := qtx.UpdateQuote(ctx, quoteDomainToGenUpdate(quote))
	if err != nil {
		return nil, fmt.Errorf("quotes repo: update quote: update quote: %w", pgerr.TranslateOne(err, domain.ErrQuoteNotFound))
	}

	affected, err := qtx.DeleteQuoteItemsByQuoteID(ctx, quote.ID)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: update quote: delete quote items: %w", pgerr.Translate(err))
	}

	if affected == 0 {
		return nil, fmt.Errorf("quotes repo: update quote: delete quote items: no items found: %w", domain.ErrInternal)
	}

	itemRows, err := insertItems(ctx, qtx, quote.Items)
	if err != nil {
		return nil, fmt.Errorf("quotes repo: update quote: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("quotes repo: update quote: commit transaction: %w", pgerr.Translate(err))
	}

	return genToQuoteDomain(quoteRow, itemRows), nil
}

// ** Inserta el quote y sus items dentro de la transaccion de qtx
func insertQuote(ctx context.Context, qtx *sqlgen.Queries, quote *quotesmod.Quote) (sqlgen.Quote, []sqlgen.QuoteItem, error) {
	quoteRow, err := qtx.CreateQuote(ctx, quoteDomainToGen(quote))
	if err != nil {
		return sqlgen.Quote{}, nil, fmt.Errorf("insert quote: %w", pgerr.Translate(err))
	}

	itemRows, err := insertItems(ctx, qtx, quote.Items)
	if err != nil {
		return sqlgen.Quote{}, nil, err
	}

	return quoteRow, itemRows, nil
}

// ** Inserta los items en batch dentro de la transaccion de qtx y devuelve las filas creadas.
// ** Si falla un item guarda el primer error y sigue leyendo el batch, Close() lo libera
func insertItems(ctx context.Context, qtx *sqlgen.Queries, items []quotesmod.Item) ([]sqlgen.QuoteItem, error) {
	rows := make([]sqlgen.QuoteItem, 0, len(items))
	if len(items) == 0 {
		return rows, nil
	}

	var batchErr error

	results := qtx.CreateQuoteItems(ctx, quoteItemsDomainToGen(items))
	results.QueryRow(func(_ int, qi sqlgen.QuoteItem, err error) {
		if err != nil {
			if batchErr == nil {
				batchErr = err
			}
			return
		}
		rows = append(rows, qi)
	})
	if err := results.Close(); err != nil && batchErr == nil {
		batchErr = err
	}

	if batchErr != nil {
		return nil, fmt.Errorf("insert quote items: %w", pgerr.Translate(batchErr))
	}

	return rows, nil
}

func (r *Repository) DeleteQuote(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, quoteQueryDuration)
	defer cancel()

	affected, err := r.queries.DeleteQuote(ctx, id)
	if err != nil {
		return fmt.Errorf("quotes repo: delete quote: %w", pgerr.Translate(err))
	}

	if affected == 0 {
		return fmt.Errorf("quotes repo: delete quote: %w", domain.ErrQuoteNotFound)
	}

	return nil
}
