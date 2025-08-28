package db

import (
	env "final/utilis"
	"os"
)

const defaultDb = "scheduler.db"

func main() {

	dbFile := "scheduler.db"
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	} else {
		dbFile = env.CheckEnv("TODO_DBFILE", defaultDb)

	}
}
