<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { browser } from '$app/env';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { allSongs, categories, setlists, findSong, type SongRef } from '#lib/data.js';
	import { parseQuery, matchesQuery } from '#lib/search.js';
	import { loadFavorites } from '#lib/favorites.js';
	import SearchBox from '#lib/components/SearchBox.svelte';

	// The search text lives in the URL (?q=), so following the header link back
	// to "/" leaves the results and shows the home page again. The guard keeps
	// the prerenderer from touching the query string at build time.
	const query = $derived(browser ? page.url.searchParams.get('q') ?? '' : '');

	function setQuery(value: string) {
		const url = new URL(page.url.href);
		if (value === '') url.searchParams.delete('q');
		else url.searchParams.set('q', value);
		// Replaces the entry so typing doesn't fill up the history.
		goto(url, { replace: true, reset: false });
	}

	// Starred songs, resolved to SongRefs; localStorage only exists client-side.
	let favorites = $state<SongRef[]>([]);
	onMount(() => {
		favorites = loadFavorites()
			.map((key) => {
				const [category, ...rest] = key.split('/');
				return findSong(category, rest.join('/'));
			})
			.filter((s): s is SongRef => s !== undefined)
			.sort((a, b) => a.title.localeCompare(b.title, 'it'));
	});

	const filtered = $derived.by(() => {
		if (query.trim() === '') return [];
		const q = parseQuery(query);
		return allSongs.filter((s) => matchesQuery(s, q));
	});
</script>

<svelte:head>
	<title>Canzoniere Alessandria 2</title>
</svelte:head>

<SearchBox bind:value={() => query, setQuery} placeholder="Cerca una canzone… (anche per #tag)" />

{#if query.trim() !== ''}
	<ul class="songs">
		{#each filtered as song (song.category + '/' + song.slug)}
			<li>
				<a
					href={resolve(`s/${song.category}/${song.slug}/`)}
				>
					<span class="title">{song.title}</span>
					{#if song.artist}<span class="artist">{song.artist}</span>{/if}
				</a>
			</li>
		{:else}
			<li class="none">Nessuna canzone trovata.</li>
		{/each}
	</ul>
{:else}
	{#if favorites.length > 0}
		<h2>Preferiti</h2>
		<ul class="songs">
			{#each favorites as song (song.category + '/' + song.slug)}
				<li>
					<a
						href={resolve(`s/${song.category}/${song.slug}/`)}
					>
						<span class="title">★ {song.title}</span>
						{#if song.artist}<span class="artist">{song.artist}</span>{/if}
					</a>
				</li>
			{/each}
		</ul>
	{/if}

	<h2>Categorie</h2>
	<div class="grid">
		{#each categories as cat (cat.name)}
			<a class="card" href={resolve(`c/${cat.name}/`)}>
				<span class="label">📁 {cat.label}</span>
				<span class="count">{cat.count} {cat.count === 1 ? 'canzone' : 'canzoni'}</span>
			</a>
		{/each}
	</div>

	{#if setlists.length > 0}
		<h2>Scalette</h2>
		<div class="grid">
			{#each setlists as setlist (setlist.name)}
				<a class="card" href={resolve(`k/${setlist.name}/`)}>
					<span class="label">🗓️ {setlist.title}</span>
					<span class="count">{setlist.songs.length} {setlist.songs.length === 1 ? 'canzone' : 'canzoni'}</span>
				</a>
			{/each}
		</div>
	{/if}
{/if}

<style>
	h2 {
		font-size: var(--text-lg);
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--muted);
		margin: var(--space-9) 0 var(--space-4);
	}

	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
		gap: var(--space-4);
	}

	.card {
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		padding: var(--space-6);
		text-decoration: none;
		color: inherit;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.card .label {
		font-weight: 600;
	}

	.card .count {
		font-size: var(--text-sm);
		color: var(--muted);
	}

	.songs {
		list-style: none;
		margin: var(--space-6) 0 0;
		padding: 0;
	}

	.songs li {
		border-bottom: 1px solid var(--border);
	}

	.songs a {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-5);
		padding: var(--space-5) var(--space-1);
		text-decoration: none;
		color: inherit;
	}

	.songs .title {
		font-weight: 500;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.songs .artist {
		font-size: var(--text-sm);
		color: var(--muted);
		text-align: right;
	}

	.none {
		padding: var(--space-5) var(--space-1);
		color: var(--muted);
	}
</style>
