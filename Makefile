.PHONY: editor reader build setlists export-chordpro-config

editor:
	cd editor && npm run dev

reader:
	cd reader && npm run dev

build:
	@rm -f canzoniere.pdf
	docker run -v ${PWD}:/data -w /data chordpro/chordpro:latest chordpro canzoni/**/*.cho --output=canzoniere.pdf --config=modern3 --transcode=latin --config=chordpro.json --front-matter=front.pdf --back-matter=back.pdf

setlists:
	@rm -f scalette/*.pdf
	cd printer && go build -o printer .
	@for f in scalette/*.json; do \
		out=$${f%.json}.pdf; \
		echo "Building $$out"; \
		./printer/printer -input=$$f -output=$$out -songs=canzoni; \
	done

export-chordpro-config:
	@rm -f canzoniere.pdf
	docker run -v ${PWD}:/data -w /data chordpro/chordpro:latest chordpro --config=modern3 --config=chordpro.json --print-final-config > config.json
