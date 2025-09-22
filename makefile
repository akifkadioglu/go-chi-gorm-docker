build:
	docker compose -f docker-compose.yaml build

hub-push:
	docker buildx build \
    		--platform linux/amd64 \
    		-t digiroomapp/digiroom-app:prod \
    		. --push

hot:
	docker compose -f docker-compose.dev.yaml up

kill:
	@docker ps -q --filter "publish=3000" | xargs -r docker stop
	@docker ps -q --filter "publish=5432" | xargs -r docker stop
	@docker ps -q --filter "publish=6379" | xargs -r docker stop

swag:
	swag init && rm -f docs/docs.go docs/docs_test.go

db-reset:
	docker exec -i digiroom-psql psql -U digiroom -d digiroom -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

short-info:
	go run script/datas.go