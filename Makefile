tests:
	JWT_SECRET=12345 \
	bash bin/app/tests.sh

start:
	JWT_SECRET=12345 \
	SERVER_ADDRESS=":8000" \
	DATABASE_DSN=postgres://postgres:postgres@localhost:5433/service_credentials?sslmode=disable \
	bash bin/app/start.sh

git-hook:
	bash bin/support/githook.sh

proto:
	bash bin/app/proto.sh

database-start:
	bash bin/database/start.sh

database-stop:
	bash bin/database/stop.sh