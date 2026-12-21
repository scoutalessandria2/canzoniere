# printer

Tool in Go che stampa in PDF una scaletta di `scalette/`: solo i testi, senza accordi, con il titolo della scaletta in cima alla prima pagina. Le canzoni le legge dai file ChordPro in `canzoni/`. Il PDF del canzoniere completo invece lo crea ChordPro (`make build`).

## Prerequisiti

- [Go](https://go.dev/) 1.21+

## Build del tool

```bash
cd printer
go build -o printer .
cd ..
```

## Il file della scaletta

Una scaletta è un file JSON in `scalette/`, per esempio `scalette/mio_evento.json`:

```json
{
	"title": "Campo estivo 2026",
	"songs": [
		"chiesa/alleluia_servire_e.cho",
		"clan/e_la_strada_si_apre.cho"
	]
}
```

- `title` è obbligatorio ed è il titolo stampato in cima al PDF.
- `songs` elenca i percorsi dei file `.cho`, relativi a `canzoni/`, nell'ordine in cui compaiono nel PDF.

Se il titolo manca, l'elenco è vuoto o un file `.cho` non esiste, il tool si ferma con un errore e non scrive il PDF.

Le scalette si creano e si modificano anche con l'editor web (vedi [`../editor/README.md`](../editor/README.md)).

## Generare il PDF

```bash
./printer/printer \
  -input=scalette/mio_evento.json \
  -output=scalette/mio_evento.pdf \
  -songs=canzoni
```

In alternativa, senza compilare il binario: `go run ./printer -input=scalette/mio_evento.json -output=scalette/mio_evento.pdf`. Per stampare tutte le scalette: `make setlists`.

### Opzioni

| Flag            | Default          | Descrizione                                           |
| --------------- | ---------------- | ----------------------------------------------------- |
| `-input`        | _(obbligatorio)_ | File JSON della scaletta                              |
| `-output`       | `setlist.pdf`    | File PDF di output                                    |
| `-songs`        | `canzoni`        | Directory contenente i file `.cho`                    |
| `-dedup-chorus` | `false`          | Sostituisce i ritornelli ripetuti identici con "Rit." |
