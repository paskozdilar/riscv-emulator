# Find all hex programs in ./prog and derive matching .bin and .run targets.
HEX_FILES = $(wildcard ./prog/*.hxt)
BIN_FILES = $(HEX_FILES:.hxt=.bin)
RUN_TARGETS = $(HEX_FILES:.hxt=.run)

# Default target: build and run every program in ./prog.
all: $(RUN_TARGETS)

# Run a compiled binary in the emulator.
# "|| true" prevents make from stopping after a program hits an unimplemented
# opcode (e.g. trailing zeros) so remaining targets in "all" still run.
%.run: %.bin
	go run . $< || true

# Assemble a human-readable .hxt file into a raw binary via cmd/hxt2bin.
%.bin: %.hxt
	go run ./cmd/hxt2bin < $< > $@

# Keep generated .bin files (make deletes intermediates which contain %).
.SECONDARY: $(BIN_FILES)

# Remove generated .bin files.
clean:
	rm -f $(BIN_FILES)

# Targets that don't represent real files on disk.
.PHONY: all clean %.run debug

# Print discovered files and derived targets for troubleshooting.
debug:
	@echo "Current dir: $(CURDIR)"
	@echo "HEX_FILES:   [$(HEX_FILES)]"
	@echo "BIN_FILES:   [$(BIN_FILES)]"
	@echo "RUN_TARGETS: [$(RUN_TARGETS)]"
