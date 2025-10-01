cd /app
/bin/goose -dir ./migrations sqlite3 ./data/data.db up
./server