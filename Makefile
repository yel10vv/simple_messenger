gen:
	go generate ./...

mock:
	mockery --config .\configs\.mockery.yaml

.PHONY: run
run:
	go run .\cmd\.


.PHONY: base_up
base_up:
	docker-compose -f docker-compose-base.yaml up

.PHONY: test_up
test_up:
	docker-compose -f docker-compose-test.yaml up


.PHONY: base_down
base_down:
	docker-compose -f docker-compose-base.yaml down

.PHONY: test_down
test_down:
	docker-compose -f docker-compose-test.yaml down


.PHONY: remove_volume
remove_volume:
	docker volume rm me_pgdata
	docker volume rm me_testpgdata

.PHONY: test_cov_all
test_cov_all:
	go test ./... -tags="unit integration" -coverprofile coverage/coverage.out.tmp
	cat coverage/coverage.out.tmp | grep -v -E "mock_|_gen.go|tmp_repository.go" > coverage/coverage.out
	rm coverage/coverage.out.tmp
	go tool cover -html coverage/coverage.out -o coverage/coverage.html	
	go tool cover -func coverage/coverage.out