package halper

import (
	"database/sql"
)

func CommitOrRollback(tx *sql.Tx) {
	err := recover()
	if err != nil {
		_ = tx.Rollback()
		panic(err) // lempar lagi error biar ketahuan
	} else {

		err := tx.Commit()
		if err != nil {
			panic(err)
		}
	}
}
