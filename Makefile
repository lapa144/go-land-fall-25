-include Makefile.private

HELP_FUN = \
	%help; while(<>){push@{$$help{$$2//'options'}},[$$1,$$3] \
	if/^([\w-_]+)\s*:.*\#\#(?:@(\w+))?\s(.*)$$/}; \
    print"$$_:\n", map"  $$_->[0]".(" "x(20-length($$_->[0])))."$$_->[1]\n",\
    @{$$help{$$_}},"\n" for keys %help; \

args := $(wordlist 2, 100, $(MAKECMDGOALS))
ifndef args
MESSAGE = "No such command (or you pass two or many targets to ). List of possible commands: make help"
else
MESSAGE = "Done"
endif

# Commands

.PHONY: help
help: ##@Help Show this help
	@echo -e "Usage: make [target] ...\n"
	@perl -e '$(HELP_FUN)' $(MAKEFILE_LIST)

.PHONY: format
format: ###@Code Format files
	golangci-lint run --no-config --enable-only wsl_v5 --fix ./$(args)/...
	golangci-lint fmt ./$(args)/...

.PHONY: rebase-on-public
rebase-on-public: ##@Git Rebase on public repo
	git remote add public-repo git@gitlab.manytask.org:hse/go/public-2025-fall.git || true
	git fetch public-repo
	git rebase public-repo/main

%::
	echo $(MESSAGE)
