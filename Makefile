PROJECTNAME=$(shell basename "$(PWD)")
GOBASE=$(shell pwd)
# PORT of .env (expanded once by make: a backtick value would nest inside the recipes' own backticks)
PORT_HTTP:=$(shell sed -n 's/^PORT=//p' .env 2>/dev/null | tail -n 1 | tr -d '"\r ')
PORT_PPROF:=$(shell sed -n 's/^PORT_PROFILE=//p' .env 2>/dev/null | tail -n 1 | tr -d '"\r ')

.PHONY: build debug release run stop doc upgrade-dependencies profile migration migration-status

# make build|run [debug|release]
# - debug, the default: race detector, and no optimisations, for a debugger
# - release: stripped, without local paths, optimised with default.pgo if there
#   is one. It needs a CPU with x86-64-v3: Intel since 2013, AMD since 2015.
# Both use CGO, so they need a C compiler to build and glibc to run.
LDFLAGS=-X github.com/roysitumorang/laukpauk/build.AppName=$(PROJECTNAME) \
	-X github.com/roysitumorang/laukpauk/build.Commit=$(shell git rev-list -1 HEAD) \
	-X github.com/roysitumorang/laukpauk/build.Time=$(shell date +%FT%T%:z)

ifneq ($(filter release,$(MAKECMDGOALS)),)
BUILD=CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v3 go build -trimpath -buildmode=pie -pgo=auto -ldflags "-s -w $(LDFLAGS)"
else
BUILD=CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -race -pgo=off -gcflags "all=-N -l" -ldflags "$(LDFLAGS)"
endif

build:
	@$(BUILD)

debug release: build
	@:

run: build stop
	@-nohup $(GOBASE)/$(PROJECTNAME) run > /dev/null 2>&1 & echo " > $(PROJECTNAME) is available at port $(PORT_HTTP) and PID $$!"

# SIGTERM, then wait (at most 30 s, more than SHUTDOWN_TIMEOUT's default 20 s) for the running requests, jobs and
# tasks to finish and the process to exit, so `make run` can take the port again
stop:
	@-if [ -z "$(PORT_HTTP)" ]; then echo " > PORT isn't set in .env"; exit 1; fi; \
	pids=$$(lsof -t -i :$(PORT_HTTP)); \
	if [ -n "$$pids" ]; then \
		kill $$pids; \
		for i in $$(seq 1 60); do kill -0 $$pids 2>/dev/null || break; sleep 0.5; done; \
		echo " > stopped PID $$pids"; \
	fi

doc:
	@echo Starting swagger generating
	@swag fmt -d ./ --exclude ./docs && swag init -g *.go

upgrade-dependencies:
	@echo Upgrading dependencies
	@go get -u ./... && go mod tidy

profile:
	@if [ -z "$(PORT_PPROF)" ]; then echo " > PORT_PROFILE isn't set in .env"; exit 1; fi
	@curl -f -o default.pgo "http://127.0.0.1:$(PORT_PPROF)/debug/pprof/profile?seconds=30"

# make migration name=add_language_to_users
# creates an empty migration; the name says what it does
export name
migration:
	@go run . migration new "$$name"

# lists the migrations, and whether each one ran
migration-status:
	@go run . migration status
