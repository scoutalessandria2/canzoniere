import { error } from '@sveltejs/kit';
import { readSetlist, setlistExists } from '#lib/server/setlists.js';
import { listAllSongs } from '#lib/server/songs.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	if (!(await setlistExists(params.name))) error(404, 'Scaletta non trovata');
	const [setlist, allSongs] = await Promise.all([readSetlist(params.name), listAllSongs()]);
	return { name: params.name, title: setlist.title, entries: setlist.songs, allSongs };
};
