# 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
test:
	rm -Rf out
	../venom run --html-report --output-dir=out --var-from-file cfg/vars.yaml -v .
	go tool covdata percent -i out/coverage
	go tool covdata textfmt -i out/coverage -o out/coverage.txt
	go tool cover -html out/coverage.txt -o out/coverage.html