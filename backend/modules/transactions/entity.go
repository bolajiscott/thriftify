package transactions

import "time"

type Transactions struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	Amount    int64
	Currency  string
}
