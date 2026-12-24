pad_zero = $(shell printf '%0$(1)d' $(2))

days_short = 1 2 3 4 5 6 7 8 9 10 11 12
days_padded = $(foreach ds,$(days_short),$(call pad_zero,2,$(ds)))

ifeq ($(time), 1)
	TIME = sh -c time\ 
endif

.SECONDEXPANSION:
day%/main: day%/main.go
	@go build -o ./$@ ./day$*

$(foreach day,$(days_padded),day$(day)/input.txt): day%/input.txt:
	@../scripts/get-input.sh 2026 $*

input-%: day$$(call pad_zero,2,$$*)/input.txt
input: day$$(call pad_zero,2,$$(day))/input.txt


$(days_padded): %: day%/main
	@$(TIME)day$@/main
	@echo

$(days_short): %: $$(call pad_zero,2,$$@)

clean: 
	rm -r day*/main

clean-inputs:
	rm -r day*/input.txt

run_all: $(days_padded)

.PHONY: clean input $(foreach ds,$(days_short),input-$(ds)) $(days_short)