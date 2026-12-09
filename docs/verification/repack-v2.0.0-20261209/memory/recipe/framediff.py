import sys, json
from pathlib import Path
import numpy as np
from PIL import Image
a, b = Path(sys.argv[1]), Path(sys.argv[2])
rows = []
for p in sorted(a.glob('*.png')):
    x = np.asarray(Image.open(p).convert('RGBA')).astype(int); y = np.asarray(Image.open(b / p.name).convert('RGBA')).astype(int)
    if x.shape != y.shape:
        rows.append((p.name, 'shape', x.shape, y.shape)); continue
    d = np.abs(x - y).max(axis=2); ys, xs = np.nonzero(d)
    rows.append((p.name, int((d > 0).sum()), int(d.max()), [int(xs.min()), int(ys.min()), int(xs.max()), int(ys.max())] if len(xs) else None, x.shape[:2]))
for r in rows: print(*r)
