M := .cache/makes
$(shell [ -d $M ] || git clone -q https://github.com/makeplus/makes $M)

include $M/init.mk
include $M/gloat.mk
include $M/perl.mk
include $M/clean.mk
include $M/shell.mk

DEMO-NAME := gloat-demo-fiber
GO-MODULE := gloat-demo/$(DEMO-NAME)
BUILD-DIR := build

BINARY := $(DEMO-NAME)
SOURCE-FILE ?= handlers.clj
SHIM-FILE := shim.go

MAKES-CLEAN := \
  $(BINARY) \
  $(BUILD-DIR) \


serve: $(BINARY)
	./$(BINARY)

build: $(BINARY)

$(BINARY): $(SOURCE-FILE) $(SHIM-FILE) $(GLOAT-DIR) $(GO) $(PERL)
	</dev/null gloat -q -f --module=$(GO-MODULE) $< -o $(BUILD-DIR)/
	perl -pe 's|GO-MODULE|$(GO-MODULE)|g' $(SHIM-FILE) > $(BUILD-DIR)/main.go
	echo 'require github.com/gofiber/fiber/v2 v2.52.6' >> $(BUILD-DIR)/go.mod
	cd $(BUILD-DIR) && $(GO) mod tidy && $(GO) build -o ../$(BINARY) .
