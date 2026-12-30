all: dev run

# Normal dev items
dev: cmds docs test images

# Run for each PR
pr: clean dev benchmark k3dtest
	@echo
	@echo "# Checking for uncommitted files"
	@git diff
	@git diff --quiet HEAD || \
		(echo -e "\n**** Uncommitted:\n`git diff --name-only HEAD`\n" ; exit 1)
	@git status --porcelain
	@test -z "`git status --porcelain`" || \
		(echo -e "\n**** Uncommitted/untracked files\n" ; exit 1)

# Run on 'master' change
master: pr push cmds-all ui.tar

MAKEFLAGS  += --no-print-directory
SHELL      := /bin/bash -o pipefail

# Notes:
# export XR_VERBOSE=[0-9]
# Override these env vars as needed:
export GIT_ORG        ?= xregistry
export GIT_REPO       ?= $(shell basename `git rev-parse --show-toplevel`)
# DOCKERHUB must end with / if it's set at all
export DOCKERHUB      ?=
export DBNAME         ?= registry
export DBHOST         ?= 127.0.0.1
export DBPORT         ?= 3306
export DBUSER         ?= root
export DBPASSWORD     ?= password
export XR_IMAGE       ?= $(DOCKERHUB)xr
export XRSERVER_IMAGE ?= $(DOCKERHUB)xrserver
export MYSQL_IMAGE    ?= mysql:8
export TAG            ?= $(shell date "+%Y%m%d-$$(git rev-parse --short HEAD)")
export XR_SPEC        ?= $(HOME)/go/src/github.com/xregistry/spec
export GIT_COMMIT     ?= $(shell git rev-list -1 HEAD)
export GIT_COMMIT12   ?= $(shell git rev-list -1 HEAD | cut -c1-12)
export PKG            := github.com/xregistry/server
export BUILDFLAGS     := -ldflags '-X=$(PKG)/common.GitCommit=$(GIT_COMMIT)'
export STATIC         := -ldflags '-X=$(PKG)/common.GitCommit=$(GIT_COMMIT) \
                         -w -extldflags "-static"' -tags netgo,osusergo -a
ifdef TEST            # Just run tests that match this regex
TEST:=-run $(TEST)
.PHONY: bogus
FORCETEST=bogus
endif
export GO_TEST        := go test $(BUILDFLAGS) -failfast $(TEST)

# Remove indentation from "go test" output - make copy-n-paste easier
export SED            ?= | sed "s/^        //"
export TIMEIT         ?= TIMEFORMAT="Time: %0lR" ; time

TESTDIRS := $(shell find . -name *_test.go -exec dirname {} \; | sort -u | grep -v -e save -e tmp)
UTESTDIRS := $(shell find . -path ./tests -prune -o -name *_test.go -exec dirname {} \; | sort -u | grep -v -e save -e tmp)

REGISTRY_FILES := $(shell find registry -type f | grep -v -e ui.tar -e "^\." )
UI_FILES       := $(shell find registry/http/ui -type f)

export XR_MODEL_PATH=.:./spec:$(XR_SPEC)

cmds: .cmds
.cmds: xrserver xr
	@touch .cmds

cmds-all: xr-all xrserver-all

errors: .errors
.errors: misc/checkerrors common/error.go
	@echo
	@echo "# Checking the errors for spec alignment"
	@misc/errOutput @misc/checkerrors core/spec.md core/model.md core/http.md
	@touch .errors

xrlint: .xrlint
.xrlint: cmds/xrlint/* cmds/xr/* cmds/xrserver/*  $(REGISTRY_FILES) \
		common/* tests/*
	@echo
	@echo "# Running xrlint looking for source issues"
	@! grep -e '	' registry/mysql/init.sql || \
		(echo "Remove tabs in init.db";exit 1)
	@misc/errOutput @go run ./cmds/xrlint --unused=false --errtest=false \
		./registry/... ./common/... ./cmds/... ./tests/...
	@touch .xrlint

utest: .utest
.utest: .cmds */*test.go
	@make mysql waitformysql
	@echo
	@echo "# Unit Testing"
	@go clean -testcache
	@echo "go test -failfast $(UTESTDIRS)"
	@$(TIMEIT) for s in $(UTESTDIRS); do \
		if ! $(GO_TEST) $$s; then exit 1; fi; done $(SED)
	@touch .utest

qtest: .qtest
.qtest: export PANICLOG=true
.qtest: .cmds */*test.go $(FORCETEST)
	@make mysql waitformysql
	@echo
	@echo "# Testing with mysql backend"
	@if curl localhost:8080 > /dev/null 2>&1 ; then \
     	echo "Stop server on :8080 first" ; exit 1 ; \
	 else true ; fi
	@go clean -testcache
	@echo "go test -failfast $(TESTDIRS) $(TEST)"
	@$(TIMEIT) for s in $(TESTDIRS); do \
		if ! $(GO_TEST) $$s; then exit 1; fi; done $(SED)
	@# go test -failfast $(TESTDIRS)
ifndef TEST
    # If we asked for certain tests, don't touch the target file
	@touch .qtest
endif

mtest: .mtest
.mtest: .cmds */*test.go
	@make mysql waitformysql  # needed for XRServerBackendOptions tests
	@echo
	@echo "# Testing with in-memory backend"
	@go clean -testcache
	@echo XR_BACKEND=memory go test -failfast $(TESTDIRS)
	@$(TIMEIT) for s in $(TESTDIRS); do \
		if ! XR_BACKEND=memory $(GO_TEST) $$s; then exit 1; fi; done $(SED)
	@# go test -failfast $(TESTDIRS)
ifndef TEST
	@touch .mtest
endif

ftest: .ftest
.ftest: .cmds */*test.go .qtest
	@echo
	@echo "# Testing with mysql w/o deleting the Registry after each one"
	@go clean -testcache
	@echo NO_DELETE_REGISTRY=1 go test -failfast $(TESTDIRS)
	@$(TIMEIT) NO_DELETE_REGISTRY=1 $(GO_TEST) $(TESTDIRS) $(SED)
	@touch .ftest

test: .test
.test: .xrlint .errors .mtest .qtest .ftest .testimages
	@msg=`gofmt -l .` && [ -z "$$msg" ] || \
		( echo -e "\n**** Run gofmt:\n$$msg\n" ; exit 1 )
	@touch .test

benchmark: .benchmark
.benchmark: .cmds .mtest .ftest
	@echo
	@echo "# Benchmark in-memory"
	@XR_BACKEND=memory misc/largetest
	@echo
	@echo "# Benchmark mysql"
	@misc/largetest
	@touch .benchmark

# specattrs.js is checked in so that people can download it w/o needing to
# build the entire server themselves.
registry/http/ui/specattrs.js: cmds/genspecattrs/* registry/entity.go
	@echo
	@echo "# Rebuilding registry/http/ui/specattrs.js"
	@go run ./cmds/genspecattrs

xrserver: registry/http/ui/specattrs.js cmds/xrserver/* \
		common/* $(REGISTRY_FILES)
	@echo
	@echo "# Building xrserver"
	@misc/errOutput -"go build -o $@ cmds/xrserver/*.go" \
		go build $(BUILDFLAGS) -o $@ cmds/xrserver/*.go

ui.tar: .ui.tar
.ui.tar: registry/http/ui/specattrs.js $(UI_FILES)
	@(cd registry/http/ui ; \
	  cat specattrs.js | sed "s/\$$COMMIT/$(GIT_COMMIT12)/g" > tmp.js ; \
	  tar --transform='s/tmp.js/specattrs.js/' -X specattrs.js -czf ui.tar * )
	@rm -f registry/http/ui/tmp.js
	@touch .ui.tar

xrserver-all: .xrserver-all
.xrserver-all: xrserver
	@echo "# Building xrserver for all platforms"
	GOOS=windows go build $(STATIC) -o xrserver.windows.exe cmds/xrserver/*.go
	GOOS=linux GOARCH=amd64 go build $(STATIC) -o xrserver.linux.amd64 cmds/xrserver/*.go
	GOOS=linux GOARCH=arm64 go build $(STATIC) -o xrserver.linux.arm64 cmds/xrserver/*.go
	GOOS=darwin GOARCH=amd64 go build $(STATIC) -o xrserver.mac.amd64 cmds/xrserver/*.go
	GOOS=darwin GOARCH=arm64 go build $(STATIC) -o xrserver.mac.arm64 cmds/xrserver/*.go
	@touch .xrserver-all

# td_tree_gen.go is checked in; it holds the Run()/DependsOn() relationships
# between the conform tests (for "xr conform --tree").
cmds/xr/td_tree_gen.go: cmds/gentesttree/* $(filter-out cmds/xr/td_tree_gen.go,$(wildcard cmds/xr/*.go))
	@echo
	@echo "# Rebuilding cmds/xr/td_tree_gen.go"
	@go run ./cmds/gentesttree

xr: cmds/xr/td_tree_gen.go cmds/xr/* common/* registry/*
	@echo
	@echo "# Building xr (cli)"
	@misc/errOutput -"go build -o $@ cmds/xr/*.go" \
		go build $(BUILDFLAGS) -o $@ cmds/xr/*.go

docs: docs/xr_help.md docs/xrserver_help.md

# The code-modified help files are checked in so that people can see them
# via github w/o rebuilding the cli/server themselves.
docs/xr_help.md docs/xrserver_help.md: xr xrserver
	@echo
	@echo "# Regenerating the help text for the docs"
	@# Just insert the --help-all text in-between the START/END placeholders
	@(echo '```yaml' && ./xr --help-all && echo '```') | \
	awk '/<!-- XR HELP START -->/{p=1; print; next} \
	  /<!-- XR HELP END -->/{p=0; \
	  while((getline line < "/dev/stdin") > 0) \
	    print line; print; next} !p&&p!=1{print}' docs/xr_help.md > tmp.md
	@mv tmp.md docs/xr_help.md
	@(echo '```yaml' && ./xrserver --help-all && echo '```') | \
	awk '/<!-- XRSERVER HELP START -->/{p=1; print; next} \
	  /<!-- XRSERVER HELP END -->/{p=0; \
	  while((getline line < "/dev/stdin") > 0) \
	    print line; print; next} !p&&p!=1{print}' docs/xrserver_help.md > tmp.md
	@mv tmp.md docs/xrserver_help.md

xr-all: .xr-all
.xr-all: xr
	@echo "# Building xr for all platforms"
	GOOS=windows go build $(STATIC) -o xr.windows.exe cmds/xr/*.go
	GOOS=linux GOARCH=amd64 go build $(STATIC) -o xr.linux.amd64 cmds/xr/*.go
	GOOS=linux GOARCH=arm64 go build $(STATIC) -o xr.linux.arm64 cmds/xr/*.go
	GOOS=darwin GOARCH=amd64 go build $(STATIC) -o xr.mac.amd64 cmds/xr/*.go
	GOOS=darwin GOARCH=arm64 go build $(STATIC) -o xr.mac.arm64 cmds/xr/*.go
	@touch .xr-all

images: .images
.images: .cmds docs misc/waitformysql \
		misc/Dockerfile-* misc/start
	@echo
	@echo "# Building the container images"
	@rm -rf .spec
	@mkdir -p .spec
ifdef XR_SPEC
	@! test -d "$(XR_SPEC)" || \
		(echo "# Copy xReg spec files so 'docker build' gets them" && \
		cp -r "$(XR_SPEC)/"* .spec/  )
endif
	@misc/errOutput -"docker build -f misc/Dockerfile-xr -t $(XR_IMAGE) \
		--no-cache ." \
		docker build -f misc/Dockerfile-xr \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) -t $(XR_IMAGE) --no-cache .
	@misc/errOutput -"docker build -f misc/Dockerfile-xrserver \
		-t $(XRSERVER_IMAGE) --no-cache ." \
		docker build -f misc/Dockerfile-xrserver \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) -t $(XRSERVER_IMAGE) --no-cache .
	@misc/errOutput -"docker build -f misc/Dockerfile-mysql \
		-t $(XRSERVER_IMAGE)-mysql --no-cache ." \
	    docker build -f misc/Dockerfile-mysql \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) -t $(XRSERVER_IMAGE)-mysql \
		--no-cache .
	@misc/errOutput -"docker build -f misc/Dockerfile-memory \
		-t $(XRSERVER_IMAGE)-memory --no-cache ." \
	    docker build -f misc/Dockerfile-memory \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) -t $(XRSERVER_IMAGE)-memory \
		--no-cache .
	@rm -rf .spec
	@touch .images

testimages: .testimages
.testimages: .images
	@echo
	@echo "# Verifying the images"
	@make mysql waitformysql
	@misc/errOutput docker run --network host $(XR_IMAGE)
	@misc/errOutput docker run --network host \
		$(XRSERVER_IMAGE) --backend=memory --samples --verify
	@misc/errOutput docker run --network host \
		$(XRSERVER_IMAGE)-memory --samples --verify
	@misc/errOutput docker run --network host \
		$(XRSERVER_IMAGE) run -v --recreatedb --samples --verify
	@misc/errOutput docker run --network host \
		-e XR_BACKEND=mysql,host=$(DBHOST),port=$(DBPORT),user=$(DBUSER),dbname=$(DBNAME) \
		$(XRSERVER_IMAGE) -v --recreatedb --samples --verify
	@touch .testimages

push: .push
.push: .images
	@echo "Create a 'today' version of each image and push them"
	docker tag $(XR_IMAGE) $(XR_IMAGE):$(TAG)
	docker tag $(XRSERVER_IMAGE) $(XRSERVER_IMAGE):$(TAG)
	docker tag $(XRSERVER_IMAGE)-mysql $(XRSERVER_IMAGE)-mysql:$(TAG)
	docker tag $(XRSERVER_IMAGE)-memory $(XRSERVER_IMAGE)-memory:$(TAG)
	docker push -q $(XR_IMAGE):$(TAG)
	docker push -q $(XRSERVER_IMAGE):$(TAG)
	docker push -q $(XRSERVER_IMAGE)-mysql:$(TAG)
	docker push -q $(XRSERVER_IMAGE)-memory:$(TAG)
	@echo "Now push 'latest' - not sure we actually need to do this"
	docker push -q $(XR_IMAGE)
	docker push -q $(XRSERVER_IMAGE)
	docker push -q $(XRSERVER_IMAGE)-mysql
	docker push -q $(XRSERVER_IMAGE)-memory
	@touch .push

start: mysql cmds waitformysql
	@echo
	@echo "# Starting xrserver"
	./xrserver -vv --rootapp=xreg --ui-dir registry/http/ui $(VERIFY)

# Same as "start" but serves HTTPS with a temporary self-signed cert
starthttps: mysql cmds waitformysql
	@echo
	@echo "# Starting xrserver (HTTPS)"
	misc/runhttps -vv --rootapp=xreg --ui-dir registry/http/ui $(VERIFY)

notest run local: mysql cmds waitformysql
	@echo
	@echo "# Starting xrserver from scratch"
	./xrserver -vv --rootapp=xreg --recreatedb --samples --ui-dir registry/http/ui $(VERIFY)

docker-mysql: images
	docker run -ti -p 8080:8080 $(XRSERVER_IMAGE)-mysql -vv --samples

large:
	# Run the xrserver with a ton of data
	@XR_LOAD_LARGE=1 make run

docker: mysql images waitformysql
	@echo
	@echo "# Starting xrserver in Docker from scratch"
	docker run -ti -p 8080:8080 --network host $(XRSERVER_IMAGE) -vv
		--recreatedb --samples $(VERIFY)

mysql:
	@docker container inspect mysql > /dev/null 2>&1 || \
	(echo && echo "# Starting mysql" && \
	docker run -q -d --rm -ti -e MYSQL_ROOT_PASSWORD="$(DBPASSWORD)" \
		-p $(DBPORT):$(DBPORT) --name mysql $(MYSQL_IMAGE) \
		--port $(DBPORT) > /dev/null )

		@ # -e MYSQL_USER=$(DBUSER) \
		# --tmpfs /var/lib/mysql \
		# -v $(PWD)/.mysql-data:/var/lib/mysql \

waitformysql:
	@while ! docker run -q --network host $(MYSQL_IMAGE) mysqladmin \
		-h $(DBHOST) -P $(DBPORT) -s ping ;\
	do \
		echo "Waiting for mysql" ; \
		sleep 2 ; \
	done

mysql-client: mysql waitformysql
	@(docker container inspect mysql-client > /dev/null 2>&1 && \
		echo "Attaching to existing client... (press enter for prompt)" && \
		docker attach mysql-client) || \
	docker run -ti --rm --network host --name mysql-client $(MYSQL_IMAGE) \
		mysql --host $(DBHOST) --port $(DBPORT) \
		--user $(DBUSER) --password="$(DBPASSWORD)" \
		--protocol tcp || \
		echo "If it failed, make sure mysql is ready"

k3dtest: .k3dtest
.k3dtest: .images misc/k3dtest
	@echo
	@echo "# Testing deployment into K8s via k3d"
	@misc/k3dtest
	@touch .k3dtest

prof: xrserver
	@# May need to install: apt-get install graphviz
	NO_DELETE_REGISTRY=1 \
		$(GO_TEST) -cpuprofile cpu.prof -memprofile mem.prof -bench . \
		github.com/$(GIT_ORG)/$(GIT_REPO)/tests
	@# go tool pprof -http:0.0.0.0:9999 cpu.prof
	@go tool pprof -top -flat cpu.prof | sed -n '0,/flat/p;/xreg/p' | more
	@rm -f cpu.prof mem.prof tests.test

devimage: .devimage
.devimage: Makefile misc/Dockerfile-dev
	@# See the misc/Dockerfile-dev for more info
	@echo
	@echo "# Build the dev image"
	@misc/errOutput docker build -t $(DOCKERHUB)xrdev --no-cache \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) -f misc/Dockerfile-dev .
	@touch .devimage

testdev: devimage
	@# See the misc/Dockerfile-dev for more info
	@echo
	@echo "# Make sure mysql isn't running"
	-docker rm -f mysql > /dev/null 2>&1
	@echo
	@echo "## Build, test and run the xrserver all within the dev image"
	docker run -ti -v /var/run/docker.sock:/var/run/docker.sock \
		-e VERIFY=--verify --network host $(DOCKERHUB)xrdev make clean pr all
	@echo "## Done testing the dev image"

devenv: devimage mysql waitformysql
	@docker image ls | grep $(DOCKERHUB)xrdev > /dev/null || \
		make devimage
	docker run -ti \
		-e DBHOST=$(DBHOST) -e XR_BACKEND=host=$(DBHOST) \
		-p 8080:8080 \
		-v $(HOME)/.bashrc:/root/.bashrc:ro \
		-v $(PWD):/go/src/github.com/xregistry/server \
		-v /var/run/docker.sock:/var/run/docker.sock \
		$(DOCKERHUB)xrdev bash

clean:
	@echo
	@echo "# Cleaning"
	@rm -f registry/http/ui/specattrs.js registry/http/ui/ui.tar
	@rm -f cmds/xr/td_tree_gen.go
	@rm -f cpu.prof mem.prof
	@rm -f xrserver xrserver.linux* xrserver.mac* xrserver.windows*
	@rm -f xr xr.linux* xr.mac* xr.windows.*
	@rm -f .errors .xrlint .cmds .utest .mtest .qtest .ftest .test \
		.testimages .devimage .images .push \
		.xr-all .xrserver-all .k3dtest .benchmark
	@go clean -cache -testcache
	@-! which k3d > /dev/null || k3d cluster delete xreg > /dev/null 2>&1
	@-docker rm -f mysql mysql-client > /dev/null 2>&1
	@# do "sleep" so that "docker system prune" won't delete the mysql image
	@# -docker run -d -ti --rm $(MYSQL_IMAGE) sleep 5 > /dev/null 2>&1
	@-docker system prune -f -a --volumes > /dev/null
	@rm -rf ./.mysql-data
