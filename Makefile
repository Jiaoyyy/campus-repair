.PHONY: check check-backend check-web check-api

check: check-backend check-web check-api
	@echo "PASS: backend, frontend and isolated work-order API checks"

check-backend:
	@set -e; image=$$(docker build -q --target build backend); \
	docker run --rm "$$image" sh -ec 'go test -count=1 ./... && go vet ./...'

check-web:
	docker build --target build -f deploy/web.Dockerfile .
	node --experimental-transform-types apitest/presentation_checks.mjs
	node --experimental-transform-types apitest/visit_presentation_checks.mjs
	node --experimental-transform-types apitest/dorm_memory_checks.mjs
	node --experimental-transform-types apitest/assistant_stream_checks.mjs
	node --experimental-transform-types apitest/navigation_checks.mjs

check-api:
	python3 apitest/run_isolated_check.py
