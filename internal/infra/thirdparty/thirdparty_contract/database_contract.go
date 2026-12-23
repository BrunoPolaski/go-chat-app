package thirdparty_contract

import (
	"database/sql"

	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
)

type DatabaseContract interface {
	Connect() (*sql.DB, error)
	Disconnect() *utility.RestErr
}
