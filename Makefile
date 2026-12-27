.PHONY: verify fmt vet test api

verify: fmt vet test api

fmt:
	gofmt -l .

vet:
	go vet ./...

test:
	go test -count=1 ./...

api:
	newman run postman/addis-eats.json \
		-e postman/local.postman_environment.json \
		--env-var "customer_password=$$TEST_PASSWORD" \
		--reporters cli
