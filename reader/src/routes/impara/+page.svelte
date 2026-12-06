<script lang="ts">
	import { resolve } from '$app/paths';
	import ChordDiagram from '@canzoniere/shared/ChordDiagram.svelte';
	import CapoFinder from '#lib/components/CapoFinder.svelte';
	import ChordBuilder from '#lib/components/ChordBuilder.svelte';
	import ChordChange from '#lib/components/ChordChange.svelte';
	import FretboardMap from '#lib/components/FretboardMap.svelte';
	import StringTuner from '#lib/components/StringTuner.svelte';
	import StrumTrainer from '#lib/components/StrumTrainer.svelte';
	import { transposeChord } from '@canzoniere/shared/chords';

	// Movable-capo demo: the shapes stay the same, the sounding chord follows
	// the capo position one semitone per fret.
	const CAPO_SHAPES = ['Do', 'Re', 'Mi', 'Sol', 'La', 'Mim', 'Lam'];
	let capo = $state(2);

	const NOTES = ['Do', 'Do#', 'Re', 'Re#', 'Mi', 'Fa', 'Fa#', 'Sol', 'Sol#', 'La', 'La#', 'Si'];
</script>

<svelte:head><title>Impara la chitarra — Canzoniere Alessandria 2</title></svelte:head>
<nav><a href="{resolve('/')}">← Canzoniere</a></nav>
<h1>Impara la chitarra</h1>
<p class="intro">
	Tutto quello che serve per iniziare ad accompagnare le canzoni: com'è fatta la chitarra, come si
	leggono i diagrammi, come sono costruiti gli accordi, a cosa serve il capotasto mobile e come si tiene
	il ritmo. Molti esempi puoi toccarli e sentirli suonare: i suoni li crea il telefono, quindi
	li senti anche senza rete.
</p>

<h2>La chitarra e le corde</h2>
<div class="card">
	<p>Le parti che servono per capire tutto il resto:</p>
	<ul>
		<li>
			<strong>Paletta e meccaniche</strong>: la testa della chitarra con le chiavette che tirano o
			allentano le corde per accordarle.
		</li>
		<li>
			<strong>Manico e tasti</strong>: le barrette metalliche dividono il manico in tasti. Se premi
			una corda su un tasto, la accorci e la nota sale.
		</li>
		<li>
			<strong>Capotasto</strong>: il listello bianco dove finisce il manico e iniziano le corde. Una
			corda suonata senza premere niente si dice <em>a vuoto</em>.
		</li>
		<li>
			<strong>Cassa e ponte</strong>: la cassa amplifica il suono, il ponte fissa le corde
			all'altra estremità.
		</li>
	</ul>
	<p>
		Le corde sono sei: la 1ª è la più sottile, la 6ª la più grossa (quella in alto quando suoni).
		Dalla 6ª alla 1ª, le corde accordate danno queste note:
	</p>
	<p class="tuning">
		<span>Mi</span><span>La</span><span>Re</span><span>Sol</span><span>Si</span><span>Mi</span>
	</p>
	<p class="hint">
		La 6ª e la 1ª sono entrambe Mi: quella grossa si chiama «Mi basso», quella sottile «Mi
		cantino». Per accordare la chitarra usa un accordatore (ci sono molte app gratuite per il telefono): all'inizio
		è la cosa più semplice e sicura.
	</p>
</div>

<h2>Come si tiene la chitarra</h2>
<div class="card">
	<ul>
		<li>
			Siediti sul bordo della sedia con la schiena dritta e appoggia la chitarra sulla gamba dalla
			parte della mano che suona le corde. La cassa poggia contro il busto e il manico punta un po'
			verso l'alto.
		</li>
		<li>
			La mano che preme le corde non regge la chitarra: anche se togli la mano, lo strumento deve restare
			in posizione da solo. Se scivola, la mano sinistra si irrigidisce e gli accordi non suonano
			puliti.
		</li>
		<li>
			<strong>Pollice</strong> dietro il manico, più o meno in mezzo, non aggrappato sopra il bordo.
			Le altre dita, ben arcuate, premono le corde con la punta: per questo servono unghie corte.
		</li>
		<li>
			<strong>Polso</strong> in fuori, ma non piegato all'estremo: se senti dolore, quasi sempre il polso è
			troppo storto o la spalla è sollevata.
		</li>
	</ul>
	<p class="hint">
		In cerchio intorno al fuoco si finisce a suonare in piedi o accovacciati: cerca comunque di
		tenere il manico alto e il polso libero, altrimenti i barrè diventano impossibili.
	</p>
</div>

<h2>Accordare a orecchio</h2>
<div class="card">
	<p>
		Con l'accordatore è tutto più semplice, ma capita di non averlo. Tocca una corda qui sotto per
		sentire la nota che deve dare e confrontarla con quella della tua chitarra:
	</p>
	<StringTuner />
	<p>
		Se almeno una corda è accordata, puoi accordare le altre con il <strong>trucco del 5º
		tasto</strong>: una corda premuta al 5º tasto dà la stessa nota della corda accanto, più sottile,
		suonata a vuoto. Vale per tutte le coppie tranne una:
	</p>
	<ul>
		<li>6ª al 5º tasto = 5ª a vuoto (La)</li>
		<li>5ª al 5º tasto = 4ª a vuoto (Re)</li>
		<li>4ª al 5º tasto = 3ª a vuoto (Sol)</li>
		<li>3ª al <strong>4º</strong> tasto = 2ª a vuoto (Si), l'eccezione</li>
		<li>2ª al 5º tasto = 1ª a vuoto (Mi)</li>
	</ul>
	<p class="hint">
		Suona le due corde una dopo l'altra e gira la meccanica di quella da accordare finché il
		«battimento», quel pulsare che senti quando due note sono vicine ma non uguali, sparisce. Raggiungi
		la nota giusta sempre tendendo la corda: se la superi, allentala un po' e poi torna su.
	</p>
</div>

<h2>Come leggere un diagramma</h2>
<div class="card">
	<div class="row">
		<div class="figure">
			<ChordDiagram name="Mi" scale={2.6} />
		</div>
		<ul>
			<li>
				Le linee verticali sono le 6 corde: a sinistra la 6ª (Mi basso), a destra la 1ª (Mi
				cantino).
			</li>
			<li>Le linee orizzontali sono le barrette: lo spazio tra due barrette è un tasto.</li>
			<li>
				I pallini segnano dove premere; il numero dentro indica il dito: 1 indice, 2 medio, 3 anulare, 4
				mignolo.
			</li>
			<li>
				Un cerchietto sopra una corda vuol dire che va suonata a vuoto; una ✕ vuol dire che non va
				suonata.
			</li>
			<li>
				Se accanto al diagramma c'è un numero, la griglia non parte dal capotasto ma da quel
				tasto.
			</li>
		</ul>
	</div>
	<p class="hint">
		Premi le corde con la punta delle dita, vicino alla barretta, dalla parte della cassa, e tieni il
		pollice dietro il manico. All'inizio i polpastrelli fanno male: è normale, e il dolore passa
		in pochi giorni.
	</p>
</div>

<h2>Che nota fa ogni tasto</h2>
<div class="card">
	<p>
		Le note sono 12 e poi si ripetono. La distanza tra una e la successiva si chiama
		<em>semitono</em>, e sulla chitarra un semitono corrisponde a un tasto:
	</p>
	<p class="notes">
		{#each NOTES as n (n)}<span class:alt={n.includes('#')}>{n}</span>{/each}
	</p>
	<p>
		Le cinque note con il <em>diesis</em> (#) hanno due nomi per lo stesso tasto: Re# è un Re alzato
		di un semitono, ma è anche un Mi abbassato di un semitono, cioè un Mi <em>bemolle</em> (Mi♭).
		Qui e nei diagrammi trovi sempre i diesis; nei nomi degli accordi può comparire il bemolle.
	</p>
	<p>
		Ogni corda a vuoto suona la sua nota, e ogni tasto in più la alza di un semitono. La 3ª corda a
		vuoto è un <strong>Sol</strong>: premuta al 1º tasto dà Sol#, al 2º La, al 3º La#.
	</p>
	<p>
		Nella tabella qui sotto le corde sono in orizzontale, una per riga, dalla 6ª alla 1ª: è la
		stessa fila di corde dei diagrammi, girata di un quarto di giro.
	</p>
	<FretboardMap interactive />
	<p class="hint">
		Dopo 12 tasti le note ricominciano: al 12º tasto ogni corda ridà la sua nota a vuoto, un'ottava
		sopra. Prova a cercare la stessa nota su corde diverse: il La della 5ª a vuoto lo ritrovi sulla
		3ª al 2º tasto, ed è per questo che lo stesso accordo si può fare in più punti del manico.
	</p>
</div>

<h2>Da dove nascono gli accordi</h2>
<div class="card">
	<p>
		Un accordo è un gruppo di note suonate insieme. La sua forma non va imparata a memoria come
		un disegno: è solo il modo più comodo di avere sotto le dita le note che servono. Gli accordi
		delle canzoni sono quasi tutti <em>triadi</em>: tre note scelte così, partendo dalla nota che dà il nome
		all'accordo (la <em>fondamentale</em>):
	</p>
	<ul>
		<li>
			<strong>Accordo maggiore</strong>: fondamentale + 4 semitoni (<em>terza maggiore</em>) + altri 3
			(<em>quinta</em>). Do = Do Mi Sol. Suona luminoso, allegro.
		</li>
		<li>
			<strong>Accordo minore</strong>: fondamentale + 3 semitoni (<em>terza minore</em>) + altri 4.
			Dom = Do Mi♭ Sol, dove Mi♭ è la nota che nell'elenco qui sopra si chiama Re#. Suona più
			malinconico.
		</li>
	</ul>
	<p>
		Cambia una sola nota, ma il carattere cambia del tutto. Si vede anche sulla chitarra: tra Mi e Mi
		minore la differenza è un dito.
	</p>
	<div class="row diagrams">
		<figure>
			<ChordDiagram name="Mi" scale={2.2} />
			<figcaption>Mi (maggiore)</figcaption>
		</figure>
		<figure>
			<ChordDiagram name="Mim" scale={2.2} />
			<figcaption>Mim (minore): via il dito 1</figcaption>
		</figure>
	</div>
	<p>
		Le sigle che trovi nel canzoniere si leggono così: <strong>La</strong> = La maggiore,
		<strong>Lam</strong> = La minore, <strong>La7</strong> = La con una quarta nota aggiunta (la
		<em>settima</em>). Sulle sei corde le note della triade si ripetono su più corde: per questo lo
		stesso accordo si può fare in posizioni diverse del manico.
	</p>
</div>

<h2>Costruisci un accordo</h2>
<div class="card">
	<p>
		Alla triade si può aggiungere una quarta nota, e quasi tutte le sigle strane del canzoniere
		nascono da lì. Le tre sigle che incontri più spesso:
	</p>
	<ul>
		<li>
			<strong>La settima</strong> (Sol7, Lam7): la nota che sta 10 semitoni sopra la fondamentale.
			Crea attesa e spinge verso l'accordo successivo.
		</li>
		<li>
			<strong>La settima maggiore</strong> (Domaj7): un semitono più su, cioè 11 semitoni sopra la fondamentale.
			Suona morbida e sognante, senza spingere da nessuna parte.
		</li>
		<li>
			<strong>Il sus4</strong> (Resus4): la terza sale di un semitono e diventa quarta. L'accordo
			resta in bilico, né maggiore né minore, e chiede di tornare sulla triade.
		</li>
	</ul>
	<p>
		Prendi il <strong>Lam</strong>, cioè La Do Mi. La settima di La è il Sol, e sulla chitarra ce l'hai
		già sotto le dita: la 3ª corda a vuoto <em>è</em> un Sol. Nel Lam quella corda è premuta al 2º
		tasto e suona un La, che raddoppia la fondamentale. Nella posizione di Lam7 qui sotto il Sol
		arriva invece dalla 1ª corda, al 3º tasto.
	</p>
	<p>
		Scegli la fondamentale, il tipo di accordo e cosa aggiungere: qui sotto vedi quale dito si
		sposta, quale nota ottieni e che ruolo ha nell'accordo.
	</p>
	<ChordBuilder />
	<p class="hint">
		Le posizioni sono quelle stampate nel canzoniere. Lo stesso accordo si può fare anche altrove
		sul manico: quello che conta è che ci siano le note giuste, non che ci sia quella forma.
	</p>
</div>

<h2>Passare da un accordo all'altro</h2>
<div class="card">
	<p>
		Suonare un accordo è facile, cambiarlo a tempo è la parte difficile. Il trucco è non smontare la
		mano ogni volta: quasi sempre un dito o due sono già dove servono anche nell'accordo
		successivo, e restano giù a fare da perno mentre le altre dita si spostano.
	</p>
	<ChordChange />
	<p class="hint">
		Esercizio: due accordi, quattro pennate ciascuno, senza fermarsi mai. Se il cambio arriva in
		ritardo, rallenta il tempo, non le dita. Meglio un passaggio lento e pulito che uno veloce e
		sporco.
	</p>
</div>

<h2>Il barrè</h2>
<div class="card">
	<div class="row">
		<div class="figure">
			<ChordDiagram name="Fa" scale={2.6} />
		</div>
		<div>
			<p>
				Nel barrè l'indice si stende su tutte le corde e le preme insieme sullo stesso tasto,
				facendo da capotasto mobile; le altre dita formano l'accordo nei tasti più avanti. Il Fa qui accanto è
				il primo che si incontra: un Mi spostato avanti di un tasto, con l'indice steso sul 1º.
			</p>
			<p class="hint">
				È l'ostacolo classico dei principianti: servono giorni (o settimane) di pratica. Lascialo
				per dopo e intanto leggi la sezione sul capotasto mobile: spesso il capo permette di
				evitare il barrè.
			</p>
		</div>
	</div>
</div>

<h2>Il capotasto mobile (capo)</h2>
<div class="card">
	<p>
		Il capotasto mobile è un morsetto che si aggancia al manico e preme tutte le corde sullo stesso tasto:
		è come se il manico cominciasse da lì. Le posizioni delle dita restano le stesse, ma ogni
		tasto che sali con il capo alza il suono di un semitono.
	</p>
	<p>Serve a due cose:</p>
	<ul>
		<li>
			<strong>Cambiare tonalità senza cambiare posizioni</strong>: se una canzone è troppo bassa o
			troppo alta per le voci, sposti il capo e continui a suonare le stesse posizioni.
		</li>
		<li>
			<strong>Evitare gli accordi difficili</strong>: con il capo al posto giusto molti barrè
			diventano posizioni aperte semplici.
		</li>
	</ul>
	<div class="capo">
		<div class="capo-picker">
			<span>Capo al tasto:</span>
			{#each [0, 1, 2, 3, 4, 5] as f (f)}
				<button
					class="chip"
					class:on={capo === f}
					onclick={() => capo = f}
					aria-pressed={capo === f}
				>{f === 0 ? 'senza' : f}</button>
			{/each}
		</div>
		<div class="capo-table" role="table" aria-label="Effetto del capo sugli accordi">
			<div class="capo-row head" role="row">
				<span role="columnheader">Posizione</span>
				<span role="columnheader">Suona come</span>
			</div>
			{#each CAPO_SHAPES as s (s)}
				<div class="capo-row" role="row">
					<span role="rowheader">{s}</span>
					<span role="cell" class="sounds">{transposeChord(s, capo)}</span>
				</div>
			{/each}
		</div>
		<p class="hint">
			Esempio: con il capo al 2º tasto, la posizione del Re suona come un {transposeChord('Re', 2)}.
		</p>
	</div>
	<p>
		Di solito però il problema si presenta al contrario: sai che accordo ti serve e vuoi evitare il
		barrè. Scegli l'accordo e qui sotto trovi il tasto dove mettere il capo per suonarlo in
		posizione aperta:
	</p>
	<CapoFinder />
</div>

<h2>La mano destra: il ritmo</h2>
<div class="card">
	<p>
		La mano destra suona le corde con pennate verso il basso (↓) o verso l'alto (↑), con il plettro o con il
		pollice. Il segreto è che il braccio continua a oscillare come un pendolo, sempre a tempo: per
		saltare una pennata basta non toccare le corde, senza fermare il movimento.
	</p>
	<p>Due ritmi che vanno bene per quasi tutto il canzoniere:</p>
	<ul>
		<li>
			<strong>Base</strong>: solo pennate in giù, una per battito: <span class="strum">↓ ↓ ↓ ↓</span>
		</li>
		<li>
			<strong>Il classico</strong>: <span class="strum">↓ ↓↑ ↑↓↑</span>. Mentre suoni,
			ripeti «giù, giù-su, su-giù-su».
		</li>
	</ul>
	<p>Prova a tempo: scegli il ritmo, l'accordo e la velocità, poi segui la freccia accesa.</p>
	<StrumTrainer />
	<p class="hint">
		Per cominciare, tieni un solo accordo e dai le pennate a tempo con la canzone. Poi aggiungi il
		cambio di accordo, all'inizio rallentando senza fermarti mai.
	</p>
</div>

<h2>Perché quegli accordi e non altri</h2>
<div class="card">
	<p>
		Una canzone non pesca accordi a caso: ne usa un gruppetto che sta bene insieme, quello della sua
		<em>tonalità</em>. La tonalità prende il nome dall'accordo su cui la canzone si appoggia e finisce,
		e gli altri accordi sono i suoi vicini di casa. Tre tonalità coprono buona parte del canzoniere:
	</p>
	<ul>
		<li><strong>Tonalità di Do</strong>: Do, Fa, Sol, Lam. Il giro classico è Do Sol Lam Fa.</li>
		<li><strong>Tonalità di Sol</strong>: Sol, Do, Re, Mim. Giro: Sol Re Mim Do.</li>
		<li><strong>Tonalità di La minore</strong> (malinconica): Lam, Rem, Mi o Mi7, Fa, Sol.</li>
	</ul>
	<p>
		Da qui nascono due cose che trovi spesso nel canzoniere. La prima: l'accordo che «chiama» il
		ritorno a casa è quello con la settima (Sol7 in Do, Re7 in Sol, Mi7 in La minore), ed è per questo che
		lo trovi quasi sempre in fondo alla strofa. La seconda: se una canzone è in una tonalità scomoda,
		basta spostare tutti gli accordi dello stesso numero di semitoni, senza ripensarli uno per uno: è
		proprio quello che fanno il capotasto mobile e i pulsanti per trasportare.
	</p>
	<p class="hint">
		Se non sai in che tonalità è una canzone, guarda l'ultimo accordo: nove volte su dieci è quello che
		dà il nome alla tonalità.
	</p>
</div>

<h2>Come si legge una pagina del canzoniere</h2>
<div class="card">
	<ul>
		<li>
			Ogni accordo è scritto <strong>sopra la sillaba</strong> su cui comincia, non a inizio riga: è
			lì che passi a quell'accordo, mentre canti quella sillaba.
		</li>

		<li>Se un accordo resta lo stesso per due righe, non viene ripetuto: continui a suonare quello di prima.</li>
		<li>Il ritornello è rientrato ed evidenziato: torna più volte identico, quindi conviene impararlo per primo.</li>

		<li>
			Le sigle sono in notazione latina (Do, Re, Mi), quella che si usa in Italia; su internet trovi spesso gli stessi accordi in notazione anglosassone (C, D, E).
		</li>
	</ul>
	<p>
		Nell'app ogni canzone ha i pulsanti per <strong>trasportare</strong> (spostare tutti gli accordi
		insieme, per adattarli alle voci), per <strong>semplificare</strong> (le settime e i sus
		diventano accordi base) e per nascondere del tutto gli accordi quando ti serve solo il testo.
	</p>
	<p class="hint">
		Il trasporto e il capotasto mobile risolvono lo stesso problema in due modi: il trasporto cambia
		gli accordi scritti, il capo li lascia uguali e alza il suono della chitarra.
	</p>
</div>

<h2>Da dove cominciare</h2>
<div class="card">
	<ol>
		<li>Accorda la chitarra (con un accordatore, o a orecchio col trucco del 5º tasto).</li>
		<li>Impara 2 o 3 accordi aperti e falli suonare puliti, corda per corda.</li>
		<li>Passa da un accordo all'altro lentamente, senza preoccuparti del ritmo.</li>
		<li>Aggiungi il ritmo «Base» e poi il «classico», col metronomo lento.</li>
		<li>Scegli una canzone con pochi accordi e suonala tutta, anche lentamente.</li>
	</ol>
	<p>
		Per i punti 2 e 5 c'è una pagina fatta apposta: 
		«<a href={resolve(`accordi/`)}>Cosa posso suonare</a>»
		ti dice quali accordi conviene imparare prima, come mettere le dita e quali canzoni puoi già accompagnare con quelli che sai.
	</p>
	<p>
		Con la <a href={resolve(`impostazioni/`)}>modalità studente</a> attiva, quello che c'è in questa
		pagina lo ritrovi dentro le canzoni: se tocchi un accordo sopra il testo, si apre la sua scheda; in
		ogni canzone vedi quanti accordi ti restano da imparare, e «Studia» la divide in tre passi
		(accordi, cambi e suonata finale).
	</p>
	<p class="hint">
		Meglio 10 minuti tutti i giorni che un'ora una volta a settimana. E suona con gli altri appena
		puoi: si impara il doppio.
	</p>
</div>

<style>
	nav {
		margin-bottom: var(--space-3);
	}

	nav a {
		text-decoration: none;
		font-size: var(--text-lg);
	}

	h1 {
		font-size: var(--text-4xl);
		margin: 0 0 var(--space-1);
	}

	.intro {
		margin: 0 0 var(--space-5);
		color: var(--muted);
		font-size: var(--text-md);
	}

	h2 {
		font-size: var(--text-lg);
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--muted);
		margin: var(--space-8) 0 var(--space-4);
	}

	.card {
		border: 1px solid var(--control-border);
		border-radius: var(--radius-lg);
		background: var(--surface);
		padding: var(--space-5) var(--space-6);
		font-size: var(--text-md);
	}

	.card p {
		margin: 0 0 var(--space-4);
	}

	.card p:last-child {
		margin-bottom: 0;
	}

	.card ul,
	.card ol {
		margin: 0 0 var(--space-4);
		padding-left: var(--space-8);
	}

	.card li {
		margin-bottom: var(--space-2);
	}

	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: var(--space-3) var(--space-8);
	}

	.row > ul,
	.row > div:not(.figure) {
		flex: 1 1 220px;
		min-width: 0;
	}

	.figure {
		flex: 0 0 auto;
	}

	.diagrams {
		justify-content: flex-start;
		gap: var(--space-3) var(--space-10);
		margin-bottom: var(--space-4);
	}

	.diagrams figure {
		margin: 0;
		text-align: center;
	}

	.diagrams figcaption {
		font-size: var(--text-sm);
		color: var(--muted);
		margin-top: 2px;
	}

	.tuning {
		display: flex;
		gap: var(--space-2);
	}

	.tuning span {
		flex: 0 0 auto;
		min-width: 40px;
		text-align: center;
		padding: var(--space-2) 0;
		border: 1px solid var(--control-border);
		border-radius: var(--radius-md);
		font-weight: 600;
	}

	.notes {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}

	.notes span {
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-sm);
		font-size: var(--text-sm);
		font-weight: 600;
	}

	.notes span.alt {
		color: var(--muted);
		font-weight: 400;
	}

	.hint {
		color: var(--muted);
		font-size: var(--text-sm);
	}

	.strum {
		font-weight: 700;
		letter-spacing: 0.15em;
		white-space: nowrap;
	}

	.capo-picker {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-4);
	}

	.chip {
		font: inherit;
		font-size: var(--text-md);
		min-width: 40px;
		padding: var(--space-2) var(--space-3);
		border: 1px solid var(--control-border);
		border-radius: var(--radius-pill);
		background: var(--surface);
		color: inherit;
		cursor: pointer;
		-webkit-tap-highlight-color: transparent;
	}

	.chip.on {
		background: var(--active-bg);
		border-color: var(--active-bg);
		color: var(--active-text);
	}

	.capo-table {
		max-width: 320px;
		margin-bottom: var(--space-4);
	}

	.capo-row {
		display: flex;
	}

	.capo-row span {
		flex: 1;
		padding: var(--space-2) var(--space-1);
		border-bottom: 1px solid var(--border);
		white-space: nowrap;
	}

	.capo-row.head span {
		font-size: var(--text-sm);
		color: var(--muted);
		font-weight: 600;
	}

	.capo-row:last-child span {
		border-bottom: none;
	}

	.sounds {
		color: var(--chord);
		font-weight: 600;
	}
</style>
