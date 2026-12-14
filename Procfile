tailwind: tailwindcss --watch=always -i web/input.css -o web/assets/app.css --minify
templ: templ generate --watch --proxy="http://127.0.0.1:8080" --open-browser=false
whisper: just whisper
go: sh -c 'pkill -f "[t]arget/cache/digital-aristotle"; export WHISPER_URL="${WHISPER_URL-http://127.0.0.1:8178}"; exec air'
