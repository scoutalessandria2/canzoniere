<script lang="ts">
	import { asset } from '$app/paths';
</script>

<svelte:head>
	<title>Guida · Canzoniere</title>
</svelte:head>

<div class="help">
	<h2>Guida all'uso</h2>
	<p class="intro">
		Questo editor gestisce due cose: le <strong>canzoni</strong> (testo e accordi di ogni canzone) e
		le <strong>scalette</strong> (gli elenchi di canzoni preparati per un evento). Qui sotto trovi
		le istruzioni per crearle, modificarle ed eliminarle.
	</p>
	<p>
		Nell'editor online le canzoni che salvi restano in coda su questo dispositivo finché non apri
		<strong>Invia modifiche</strong> dal menu e le invii. Le voci <strong>Categorie</strong> e
		<strong>Scalette</strong> del menu e i comandi per spostare o eliminare le canzoni compaiono solo
		nell'editor in locale.
	</p>

	<nav class="toc">
		<a href="#video">Video</a>
		<a href="#canzoni">Canzoni</a>
		<a href="#editor">Editor della canzone</a>
		<a href="#accordi">Strumenti per gli accordi</a>
		<a href="#categorie">Categorie</a>
		<a href="#scalette">Scalette</a>
	</nav>

	<section id="video">
		<h3>Video: aggiungere una canzone</h3>
		<p>
			Un minuto di video che mostra come aggiungere una canzone con la pagina «Aggiungi un testo»,
			dal titolo fino all'invio in revisione. Le istruzioni compaiono scritte sullo schermo e una voce
			le legge.
		</p>
		<!-- svelte-ignore a11y_media_has_caption -->

		<video
			class="guide-video"
			controls
			playsinline
			preload="metadata"
			src="{asset('aggiungi-un-testo.mp4')}"
		></video>
	</section>

	<section id="canzoni">
		<h3>Canzoni</h3>
		<p>
			La voce <strong>Canzoni</strong> del menu in alto apre le <strong>categorie</strong>: le
			cartelle 📁 in cui sono raggruppate le canzoni. Ogni cartella mostra quante canzoni contiene;
			cliccala per aprire l'elenco di quella categoria.
		</p>
		<dl>
			<dt>Creare</dt>
			<dd>
				Premi <strong>+ Aggiungi un testo</strong> in alto a destra. Compila almeno il
				<strong>Titolo</strong> e il <strong>Testo</strong> (sono obbligatori), scegli la categoria e
				premi <strong>Salva e apri l'editor</strong>. Il nome del file viene generato dal titolo.
			</dd>
			<dt>Modificare</dt>
			<dd>
				Apri una categoria e clicca sulla canzone: si apre l'editor. Cambia il testo, gli accordi o i
				dati in alto, poi premi <strong>Salva</strong>.
			</dd>
			<dt>Cambiare categoria</dt>
			<dd>
				Nell'editor scegli un'altra categoria nel campo <strong>Categoria</strong> e salva: la canzone viene spostata
				nella nuova cartella.
			</dd>
			<dt>Eliminare</dt>
			<dd>
				Nell'elenco della categoria premi <strong>Elimina</strong> sulla riga della canzone; ti viene
				chiesta conferma.
			</dd>
		</dl>
	</section>

	<section id="editor">
		<h3>Editor della canzone</h3>
		<p>In alto imposti i dati della canzone:</p>
		<ul>
			<li>
				<strong>Titolo</strong>
				— obbligatorio; dà anche il nome al file.
			</li>

			<li><strong>Artista</strong> — autore o interprete.</li>

			<li>
				<strong>Colonne</strong>
				— su quante colonne stampare il testo nel PDF (da 1 a 4); se lasci vuoto il campo, vale il numero predefinito.
			</li>

			<li>
				<strong>Categoria</strong>
				— la cartella che contiene la canzone; serve anche a raggruppare le canzoni nell'indice del PDF.
			</li>
		</ul>
		<p>Testo e accordi si modificano in due schede:</p>
		<ul>
			<li>
				<strong>Editor visuale</strong> — scrivi il testo e posizioni gli accordi sopra le parole
				riga per riga, senza bisogno di conoscere la sintassi ChordPro.
			</li>
			<li>
				<strong>ChordPro</strong> — il sorgente in formato ChordPro (accordi tra
				<code>[ ]</code>, direttive tra <code>{`{ }`}</code>) per chi preferisce modificarlo
				direttamente. Le
				due schede sono sincronizzate.
			</li>
		</ul>
		<p>
			L'indicatore <strong>● Modifiche non salvate</strong> compare quando hai cambiato qualcosa senza
			salvare; se provi a uscire dalla pagina ti viene chiesta conferma.
		</p>
	</section>

	<section id="accordi">
		<h3>Strumenti per gli accordi</h3>
		<p>Nella barra delle schede ci sono tre comandi che cambiano tutti gli accordi della canzone:</p>
		<ul>
			<li>
				<strong>A→La</strong> — converte gli accordi dalla notazione anglosassone (A, B, C…) a
				quella latina (La, Si, Do…).
			</li>
			<li><strong>−1</strong> — abbassa tutti gli accordi di un semitono.</li>
			<li><strong>+1</strong> — alza tutti gli accordi di un semitono.</li>
		</ul>
	</section>

	<section id="categorie">
		<h3>Categorie</h3>
		<p>
			La voce <strong>Categorie</strong> del menu apre la pagina in cui gestisci le cartelle delle
			canzoni. Ogni modifica fatta qui cambia subito cartelle e file. La categoria determina anche
			il <code>{`{tag:…}`}</code> usato per raggruppare le canzoni nell'indice del PDF.
		</p>
		<dl>
			<dt>Creare</dt>
			<dd>
				Scrivi un nome nel campo in alto e premi <strong>Crea</strong>. Il nome viene reso minuscolo
				e gli spazi sostituiti con <code>_</code> (viene creata una cartella vuota).
			</dd>
			<dt>Rinominare</dt>
			<dd>
				Premi <strong>Rinomina</strong> sulla riga, scrivi il nuovo nome e salva. La cartella viene
				rinominata e il <code>{`{tag:…}`}</code> di tutte le canzoni al suo interno viene riscritto di
				conseguenza.
			</dd>
			<dt>Riordinare</dt>
			<dd>
				Premi <strong>↑</strong> o <strong>↓</strong> sulla riga per cambiare l'ordine delle categorie.
				L'ordine scelto vale ovunque (pagina iniziale, elenchi, menu a tendina) e viene salvato nel
				file <code>.categories.json</code> dentro <code>canzoni/</code>; le categorie che non sono
				ancora nel file compaiono in fondo, in ordine alfabetico.
			</dd>
			<dt>Eliminare</dt>
			<dd>
				Premi <strong>Elimina</strong> sulla riga. Se la categoria contiene canzoni ti viene chiesto
				in quale categoria esistente spostarle; dopo lo spostamento la cartella viene rimossa. Non è
				possibile eliminare l'unica categoria rimasta.
			</dd>
		</dl>
	</section>

	<section id="scalette">
		<h3>Scalette</h3>
		<p>
			La voce <strong>Scalette</strong> del menu apre la pagina in cui gestisci le scalette. Per
			ogni scaletta la tabella mostra il titolo, il nome del file e quante canzoni contiene.
		</p>
		<dl>
			<dt>Creare</dt>
			<dd>
				Scrivi il titolo nel campo in alto e premi <strong>Crea</strong>. L'editor ricava il nome
				del file dal titolo: minuscolo, senza accenti e con <code>_</code> al posto degli spazi. Il nome del
				file entra anche nell'indirizzo della scaletta nel reader, perciò non cambia più.
			</dd>
			<dt>Comporre</dt>
			<dd>
				Apri una scaletta: a sinistra c'è l'elenco delle canzoni incluse; a destra, sotto
				<strong>Aggiungi canzoni</strong>, ci sono tutte le altre. Clicca su una di queste per aggiungerla,
				oppure cercala per titolo nel campo sopra l'elenco.
			</dd>
			<dt>Cambiare il titolo</dt>
			<dd>
				Il titolo è obbligatorio: lo modifichi nel campo <strong>Titolo</strong> in alto. Il nome
				del file resta lo stesso, così la scaletta si apre ancora dai link e dai QR
				code già condivisi.
			</dd>
			<dt>Ordinare e togliere</dt>
			<dd>
				Nell'elenco a sinistra premi <strong>↑</strong> o <strong>↓</strong> per cambiare l'ordine
				delle canzoni e <strong>✕</strong> per togliere una canzone. Il segno
				<span class="warn">⚠︎</span> accanto a una canzone vuol dire che il suo file non c'è più.
			</dd>
			<dt>Salvare</dt>
			<dd>
				Le modifiche alla scaletta non si salvano da sole: premi <strong>Salva</strong> in alto.
			</dd>
			<dt>Eliminare</dt>
			<dd>
				Nella tabella delle scalette premi <strong>Elimina</strong> sulla riga; ti viene chiesta
				conferma.
			</dd>
		</dl>
	</section>
</div>

<style>
	.help {
		max-width: 760px;
	}
	h2 {
		margin: var(--space-3) 0 var(--space-5);
	}
	.intro {
		color: var(--muted);
		line-height: 1.6;
	}
	.toc {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
		margin: var(--space-7) 0 var(--space-9);
	}
	.toc a {
		font-size: var(--text-md);
		text-decoration: none;
		color: var(--text);
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-pill);
		padding: var(--space-1) var(--space-5);
	}
	.toc a:hover {
		background: var(--accent-bg);
	}
	section {
		background: var(--surface);
		border-radius: var(--radius-lg);
		padding: var(--space-8) var(--space-8);
		margin-bottom: var(--space-7);
		box-shadow: 0 1px 3px var(--shadow-sm);
	}
	section h3 {
		margin: 0 0 var(--space-4);
		font-size: var(--text-xl);
	}
	p {
		line-height: 1.6;
	}
	ul {
		line-height: 1.6;
	}
	dl {
		margin: 0;
	}
	dt {
		font-weight: 700;
		margin-top: var(--space-5);
	}
	dd {
		margin: 0.15rem 0 0;
		line-height: 1.55;
		color: var(--text);
	}
	code {
		background: var(--surface-alt);
		border-radius: var(--radius-xs);
		padding: 0.05rem var(--space-2);
		font-size: 0.88em;
	}
	.warn {
		color: var(--danger);
	}
	.guide-video {
		display: block;
		width: 100%;
		max-width: 320px;
		border-radius: var(--radius-lg);
		box-shadow: 0 1px 6px var(--shadow);
	}
</style>
