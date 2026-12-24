import type { Summary, Title } from "./summary";
import {
	metrics,
	posterUrl,
	themes,
	type Translate,
	type Theme,
} from "./presentation";

export const formats = {
	portrait: [1080, 1350],
	story: [1080, 1920],
	square: [1080, 1080],
	landscape: [1600, 900],
} as const;
export type Format = keyof typeof formats;

async function loadPoster(t: Title) {
	if (!t.poster_path) return;
	const image = new Image();
	image.crossOrigin = "anonymous";
	image.src = posterUrl(t);
	try {
		await image.decode();
		return image;
	} catch {
		return;
	}
}

// Only titles and aggregate counts go into the PNG. Never draw private notes or usernames.
export async function renderCard(
	s: Summary,
	year: number,
	theme: Theme,
	format: Format,
	tr: Translate,
) {
	const canvas = document.createElement("canvas");
	const [w, h] = formats[format];
	canvas.width = w;
	canvas.height = h;
	const ctx = canvas.getContext("2d")!;
	const { background, accent, glow } = themes[theme];
	const wide = format === "landscape";
	const x = wide ? w * 0.75 : w / 2;
	const y = h * 0.46;
	const gradient = ctx.createRadialGradient(x, y, 0, x, y, wide ? 800 : 950);
	gradient.addColorStop(0, glow);
	gradient.addColorStop(1, background);
	ctx.fillStyle = gradient;
	ctx.fillRect(0, 0, w, h);
	const chosen = s.ranked.slice(0, format === "square" ? 5 : 3);
	const images = await Promise.all(chosen.map(loadPoster));
	await document.fonts.load("80px Shrikhand");
	const text = (
		line: string | number,
		x: number,
		y: number,
		size: number,
		color = "white",
		display = false,
		max = w * 0.89,
	) => {
		ctx.fillStyle = color;
		ctx.font = display
			? size + "px Shrikhand"
			: "bold " + size + "px sans-serif";
		ctx.textAlign = "center";
		ctx.textBaseline = "middle";
		ctx.fillText(String(line), x, y, max);
	};
	function poster(i: number, x: number, y: number, width: number, angle = 0) {
		const t = chosen[i],
			img = images[i];
		ctx.save();
		ctx.translate(x, y);
		ctx.rotate(angle);
		ctx.shadowColor = "#0009";
		ctx.shadowBlur = 30;
		ctx.shadowOffsetY = 16;
		ctx.beginPath();
		ctx.roundRect(-width / 2, -width * 0.75, width, width * 1.5, 15);
		ctx.fillStyle = background;
		ctx.fill();
		ctx.clip();
		ctx.shadowColor = "transparent";
		if (img) ctx.drawImage(img, -width / 2, -width * 0.75, width, width * 1.5);
		else {
			text("✦", 0, -width * 0.18, width * 0.3, accent);
			text(
				t.title,
				0,
				width * 0.16,
				width * 0.12,
				"white",
				false,
				width * 0.88,
			);
		}
		ctx.lineWidth = 4;
		ctx.strokeStyle = "#ffffff55";
		ctx.stroke();
		ctx.restore();
	}
	const stats = metrics(s, tr);
	if (format === "square") {
		text("Watcharr   /   " + year, w / 2, 80, 40, accent, true);
		text("Wrapped", w / 2, 218, 148, "white", true);
		const size = Math.min(265, 935 / chosen.length);
		chosen.forEach((_, i) =>
			poster(
				i,
				w / 2 + (i - (chosen.length - 1) / 2) * (size + 12),
				510,
				size,
				i % 2 ? -0.07 : 0.05,
			),
		);
		text(
			tr("My year on screen", "Mi año en pantalla"),
			w / 2,
			777,
			42,
			accent,
			true,
		);
	} else {
		const center = wide ? 397 : w / 2;
		text("Watcharr", center, wide ? 130 : 100, 48, accent, true);
		text(
			"Wrapped",
			center,
			wide ? 304 : format === "story" ? 280 : 237,
			wide ? 135 : 168,
			"white",
			true,
		);
		text(
			year,
			center,
			wide ? 503 : format === "story" ? 490 : 397,
			wide ? 202 : format === "story" ? 211 : 145,
			accent,
			true,
		);
		const cy = wide ? 413 : format === "story" ? 948 : 735;
		const width = wide ? 264 : format === "story" ? 364 : 325;
		const offset = chosen.length === 2 ? 0.35 : 0.85;
		if (chosen.length >= 2)
			poster(1, x - width * offset, cy + 35, width * 0.9, -0.21);
		if (chosen.length === 3)
			poster(2, x + width * offset, cy + 35, width * 0.9, 0.21);
		poster(0, x + (chosen.length === 2 ? width * 0.35 : 0), cy, width, -0.052);
		text("✦", x + width * 0.75, cy - width * 0.77, 96, accent);
		if (!wide) {
			const names = [chosen[1], chosen[0], chosen[2]]
				.filter(Boolean)
				.map((t) => t.title);
			const limit = format === "story" ? 50 : 60;
			let label = names.join("   /   ");
			if (label.length > limit)
				label =
					chosen[0].title.length > limit
						? chosen[0].title.slice(0, limit) + "…"
						: chosen[0].title;
			text(label, w / 2, format === "story" ? 1375 : 1068, 36);
		}
	}
	stats.forEach(([value, label], i) => {
		const two = format === "story";
		const cx = two ? 295 + 490 * (i % 2) : (w * (i + 0.5)) / 4;
		const cy = two ? 1530 + 185 * Math.floor(i / 2) : h - 151;
		text(value, cx, cy, two ? 104 : 88, accent, true);
		text(label, cx, cy + 72, two ? 36 : 30, "white", false, w / 4 - 14);
	});
	return new Promise<Blob>((resolve, reject) =>
		canvas.toBlob(
			(b) => (b ? resolve(b) : reject(new Error("PNG"))),
			"image/png",
		),
	);
}
