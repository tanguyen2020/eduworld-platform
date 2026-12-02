extends RefCounted
## Structural similarity (SSIM, Wang et al. 2004) of two captures for the renderer parity check (TC-UI-007; F138-AC-22):
## both images are scaled to the same size (at most WIDTH px wide), turned into luma (Rec. 601) and compared on 8×8
## windows (step 4) with the standard constants; the mean of the windows is returned (1 = identical). Tools/tests only.

const WIDTH: int = 320
const WINDOW: int = 8
const STEP: int = 4
const C1: float = 0.0001  # (0.01 × L)², L = 1
const C2: float = 0.0009  # (0.03 × L)²


static func ssim(a: Image, b: Image) -> float:
	var la: PackedFloat32Array = _luma(a)
	var lb: PackedFloat32Array = _luma(b)
	var w: int = mini(WIDTH, a.get_width())
	var h: int = int(round(float(a.get_height()) * float(w) / float(a.get_width())))
	var total: float = 0.0
	var count: int = 0
	var n: float = float(WINDOW * WINDOW)
	for y: int in range(0, h - WINDOW + 1, STEP):
		for x: int in range(0, w - WINDOW + 1, STEP):
			var sa: float = 0.0
			var sb: float = 0.0
			var saa: float = 0.0
			var sbb: float = 0.0
			var sab: float = 0.0
			for j: int in WINDOW:
				var row: int = (y + j) * w + x
				for i: int in WINDOW:
					var va: float = la[row + i]
					var vb: float = lb[row + i]
					sa += va
					sb += vb
					saa += va * va
					sbb += vb * vb
					sab += va * vb
			var ma: float = sa / n
			var mb: float = sb / n
			var va2: float = saa / n - ma * ma
			var vb2: float = sbb / n - mb * mb
			var cov: float = sab / n - ma * mb
			total += ((2.0 * ma * mb + C1) * (2.0 * cov + C2)) / ((ma * ma + mb * mb + C1) * (va2 + vb2 + C2))
			count += 1
	return total / float(maxi(count, 1))


static func _luma(source: Image) -> PackedFloat32Array:
	var img: Image = source.duplicate() as Image
	img.convert(Image.FORMAT_RGB8)
	var w: int = mini(WIDTH, img.get_width())
	var h: int = int(round(float(img.get_height()) * float(w) / float(img.get_width())))
	img.resize(w, h, Image.INTERPOLATE_BILINEAR)
	var out: PackedFloat32Array = PackedFloat32Array()
	out.resize(w * h)
	for y: int in h:
		for x: int in w:
			var c: Color = img.get_pixel(x, y)
			out[y * w + x] = 0.299 * c.r + 0.587 * c.g + 0.114 * c.b
	return out
