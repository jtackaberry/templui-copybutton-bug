APP := templui-copybutton-bug

.PHONY: build run clean

$(APP): *.go *.templ assets/css/output.css 
	go tool templ generate
	go build -o $(APP) .

.PHONY: run
run: $(APP)
	go run .

assets/css/output.css: assets/css/input.css *.templ
	TEMPLUI_PATH="$(go list -mod=mod -m -f {{`'{{.Dir}}'`}} github.com/templui/templui)" && \
	printf '%s\n' \
    	'@source "./**/*.templ";' \
    	"@source \"$TEMPLUI_PATH/components/**/*.templ\";" \
    	> ./assets/css/sources.generated.css && \
	tailwindcss -i ./assets/css/input.css -o ./assets/css/output.css

clean:
	rm -f $(APP) assets/css/output.css
