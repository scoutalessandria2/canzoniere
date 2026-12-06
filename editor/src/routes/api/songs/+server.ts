import { error } from '@sveltejs/kit';
import { categoryLabel } from '@canzoniere/shared/categories';
import { listCategorySummaries, writeSong, songExists } from '#lib/server/songs.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	return Response.json({ categories: await listCategorySummaries() });
};

export const POST: RequestHandler = async ({ request }) => {
	const { category, file, content } = await request.json();
	if (!category || !file || typeof content !== 'string') {
		error(400, 'category, file and content are required');
	}
	if (await songExists(category, file)) {
		error(
			409,
			`La categoria «${categoryLabel(category)}» contiene già il file «${file}»: cambia il titolo della canzone.`
		);
	}
	await writeSong(category, file, content);
	return Response.json({ ok: true, category, file }, { status: 201 });
};
