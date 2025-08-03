package account

import ("context"
		"database/sql"
		_ "github.com/lib/pq" // PostgreSQL driver
)

type Repository interface {
	CLose()
	PutAccount(ctx context.Context, account *Account) error
	GetAccountByID(ctx context.Context, id string) (*Account, error)
	ListAccounts(ctx context.Context, skip uint64, take uint64) ([]*Accounts, error)
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) (Repository, error) {
	db, err := sql.Open("postgres",url)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return &postgresRepository{db}, nil

}

func (r *postgresRepository) CLose() {
	if r.db != nil {
		r.db.Close()
	}
}

func (r *postgresRepository) Ping() error {
	return r.db.Ping()
}


func (r *postgresRepository) PutAccount(ctx context.Context, account *Account) error {
	// Implementation for inserting account into the database
	_, err :=r.db.ExecContext(ctx, "INSERT INTO accounts (id, name) VAlUES ($1, $2)", account.ID, account.Name)
	return err
}
func (r *postgresRepository) GetAccountByID(ctx context.Context, id string) (*Account, error) {
	// Implementation for retrieving account by ID from the database
	r.db.ExecContext(ctx, "SELECT id, name FROM accounts WHERE id = $1", id)
	a := &Account{}
	if err := row.scan(&a.ID, &a.Name); err != nil {
		return nil, err
	}
	return a, nil
}

func (r *postgresRepository) ListAccounts(ctx context.Context, skip uint64, take uint64) ([]*Account, error) {
	// Implementation for listing accounts with pagination
	row, err := r.db.QueryContext(
		ctx,
		"SELECT id,name FROM accounts ORDER BY id OFFEST &1 LIMIT $2",
		skip,
		take,
	)
	if err != nil {
		return nil
	}
	defer row.Close()

	accounts := []*Account{}

	for row.Next() {
		a := &Account{}
		if err := row.Scan(&a.ID, &a.Name); err == nil {
			accounts = append(accounts, *a)
		}
	}
	if err := row.Err(); err != nil {
		return nil
	}
	return accounts,nil
}