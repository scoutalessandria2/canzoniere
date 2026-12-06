<script lang="ts">
	import { resolve } from '$app/paths';
	import { allSongs, categories } from '#lib/data.js';
	import { FEEDBACK_EMAIL, feedbackHref } from '#lib/feedback.js';

	const songCount = allSongs.length;
	const categoryCount = categories.length;
</script>

<svelte:head><title>Crediti — Canzoniere Alessandria 2</title></svelte:head>
<nav><a href="{resolve('/')}">← Canzoniere</a></nav>
<h1>Crediti</h1>
<p class="intro">
	Chi ha scelto le canzoni, chi ha sviluppato l'applicazione e a chi appartengono i diritti sulle canzoni.
</p>

<h2>Le canzoni</h2>
<div class="card">
	<p>
		Le {songCount} canzoni raccolte qui, divise in {categoryCount} categorie, sono state scelte dai ragazzi
		del reparto del <strong>Gruppo Scout Alessandria 2</strong>: sono le canzoni che si cantano davvero
		attorno al fuoco, in route, alle veglie e alle messe.
	</p>
</div>

<h2>L'applicazione</h2>
<div class="card">
	<p>
		Il canzoniere digitale — la web app, l'editor delle canzoni e il PDF stampabile — è stato realizzato
		da <strong>Luca Lusso</strong>.
	</p>
	<p class="muted">
		Segnalazioni, correzioni e richieste di nuove canzoni sono benvenute: scrivile nella pagina
		<a href={resolve(`suggerimenti/`)}>Commenti e suggerimenti</a>.
	</p>
</div>

<h2>Diritti d'autore</h2>
<div class="card">
	<p>
		I testi e le musiche delle canzoni riprodotte in questa applicazione sono di proprietà dei
		rispettivi autori ed editori, ai quali appartengono tutti i diritti di utilizzazione economica
		e i diritti morali ai sensi della legge 22 aprile 1941, n. 633 sul diritto d'autore.
	</p>
	<p>
		Questa raccolta non ha alcuna finalità di lucro e non viene venduta né distribuita
		commercialmente: i testi sono riprodotti al solo scopo di studio, di preghiera e di animazione
		delle attività educative del gruppo scout.
	</p>
	<p>
		Le eventuali attribuzioni indicate nelle singole canzoni sono riportate in buona fede sulla base
		delle fonti disponibili e possono essere incomplete o imprecise.
	</p>
	<p class="muted">
		Se sei titolare dei diritti su una delle canzoni e desideri correggere l'attribuzione o richiedere
		la rimozione del testo, scrivi a
		<a
			href={feedbackHref(
				'Segnalazione diritti d’autore',
				'Indica il titolo della canzone e la richiesta (correzione dell’attribuzione o rimozione del testo).'
			)}>{FEEDBACK_EMAIL}</a
		>: chi cura il canzoniere correggerà l'attribuzione o toglierà il testo senza indugio.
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
		padding: var(--space-6);
	}

	.card p {
		margin: 0 0 var(--space-4);
		font-size: var(--text-lg);
		line-height: 1.5;
	}

	.card p:last-child {
		margin-bottom: 0;
	}

	.card p.muted {
		color: var(--muted);
		font-size: var(--text-md);
	}
</style>
