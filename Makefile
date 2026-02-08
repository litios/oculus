edgetracker:
	clang -fsanitize-coverage=trace-pc-guard -c edgetracker/edgetracker.c -o edgetracker/edgetracker.o

test1: edgetracker
	clang -fsanitize-coverage=trace-pc-guard ./testbins/test1.c edgetracker/edgetracker.o -o testbins/test1