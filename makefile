HEX_FILES = $(wildcard ./prog/*.hxt)
BIN_FILES = $(HEX_FILES:.hxt=.bin)
RUN_TARGETS = $(HEX_FILES:.hxt=.run)

all: $(RUN_TARGETS)

%.run: %.bin
	go run . $<

%.bin: %.hxt
	go run ./cmd/hxt2bin < $< > $@

clean:
	rm -f $(BIN_FILES)

.PHONY: all clean %.run debug

debug:
	@echo "Current dir: $(CURDIR)"
	@echo "HEX_FILES:   [$(HEX_FILES)]"
	@echo "BIN_FILES:   [$(BIN_FILES)]"
	@echo "RUN_TARGETS: [$(RUN_TARGETS)]"
