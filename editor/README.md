# Editor del Canzoniere

Applicazione web (SvelteKit + Svelte 5) per gestire le canzoni in `canzoni/` e le scalette in `scalette/`, con un editor visuale che permette di posizionare gli accordi sul testo senza scrivere a mano la sintassi ChordPro.

## Avvio

Prerequisiti: [Node.js](https://nodejs.org/) 20+.

```bash
cd editor
npm install
npm run dev
```

In alternativa, dalla radice del repository: `make dev`.

L'app legge e scrive direttamente i file `.cho` in `canzoni/` e i file `.json` in `scalette/`.

## Funzionalità

### Canzoni

- **Home a cartelle**: le categorie (`branco`, `reparto`, `clan`, `canti_scout`, `chiesa`, `varie`) sono mostrate come cartelle con il numero di canzoni.
- **Pagina categoria**: elenco delle canzoni con ricerca per titolo/artista, eliminazione e spostamento in un'altra categoria (lo spostamento riscrive il `{tag:...}` perché corrisponda alla nuova categoria).
- **Editor della canzone**: form dei metadati (titolo, artista, colonne, categoria — il tag è derivato dalla categoria al salvataggio, non si modifica a mano) e due schede sincronizzate:
  - **Editor visuale** — gli accordi sono "pillole" sopra il testo: clic su un carattere per aggiungere un accordo, clic su una pillola per modificarlo o rimuoverlo, trascinamento per spostarlo. Strumenti di riga per modificare il testo (Invio conferma, Esc annulla), aggiungere/eliminare righe, marcatori di ritornello e commenti.
  - **ChordPro** — sorgente grezzo con evidenziazione della sintassi (metadati, accordi, marcatori di ritornello, commenti).
- **Strumenti accordi** (in entrambe le schede): conversione da notazione anglosassone a latina (`Am` → `Lam`) e trasporto di tutti gli accordi di ±1 semitono.

### Scalette

- Elenco, creazione ed eliminazione delle scalette in `scalette/`. Per creare una scaletta basta scriverne il titolo: l'editor ne ricava il nome del file (minuscolo, senza accenti, `_` al posto degli spazi). Il nome del file non cambia più, perché entra anche nell'indirizzo della scaletta nel reader.
- Modifica di una scaletta: il titolo (obbligatorio) e le canzoni, da aggiungere, togliere e riordinare (mostrate per titolo). Il salvataggio scrive il file `.json` nel formato descritto in [`../printer/README.md`](../printer/README.md).

## Comandi

| Comando           | Descrizione                           |
| ----------------- | ------------------------------------- |
| `npm run dev`     | Server di sviluppo                    |
| `npm run build`   | Build di produzione                   |
| `npm run preview` | Anteprima della build di produzione   |
| `npm run check`   | Controllo dei tipi con `svelte-check` |
| `npm test`        | Test end-to-end con Playwright        |

## Test

I test end-to-end (Playwright) usano directory temporanee isolate (`e2e/.tmp-songs` e `e2e/.tmp-setlists`) e non toccano mai i dati reali.

```bash
npm test
```

## Variabili d'ambiente

| Variabile      | Default       | Descrizione                                |
| -------------- | ------------- | ------------------------------------------ |
| `SONGS_DIR`    | `../canzoni`  | Directory dei file `.cho`                  |
| `SETLISTS_DIR` | `../scalette` | Directory dei file `.json` delle scalette |