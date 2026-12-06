import { error } from '@sveltejs/kit';
import { findSong } from '#lib/data.js';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ params }) => {
	const song = findSong(params.category, params.slug);
	if (!song) error(404, 'Canzone non trovata');
	return { song };
};
