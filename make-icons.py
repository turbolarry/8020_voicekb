"""Render the included microphone key using Pillow."""
from PIL import Image, ImageDraw
scale = 6
n = 172 * scale
def box(x1,y1,x2,y2):
    return tuple(v * scale for v in (x1,y1,x2,y2))

mask = Image.new("L", (n,n))
d = ImageDraw.Draw(mask)
d.rounded_rectangle(box(3,3,169,169), 52*scale, 255)
d.rectangle(box(86,3,169,86), 255)
d.rectangle(box(3,86,86,169), 255)
image = Image.new("RGB", mask.size)
d = ImageDraw.Draw(image)
for y in range(n):
    t = y/n
    d.line((0,y,n,y),(round(32-16*t), round(80-42*t), round(112-48*t)))
mint = "#71f4cf"
d.rounded_rectangle(box(69,26,103,91),17*scale,mint)
d.arc(box(55,42,117,106),0,180,mint,6*scale)
d.rounded_rectangle(box(83,103,89,117),3*scale,mint)
d.rounded_rectangle(box(69,114,103,120),3*scale,mint)
for x in (34,49,64,79,94,109,124):
    d.rounded_rectangle(box(x,133,x+10,143),3*scale,"#e2f5fd")
for x,h in ((26,12),(36,30),(46,18),(126,18),(136,30),(146,12)):
    d.rounded_rectangle(box(x-3,68-h//2,x+3,68+h//2),3*scale,mint)
image.putalpha(mask)
for pixels in (86,108,128,172):
    image.resize((pixels,pixels),Image.Resampling.LANCZOS).save(f"icon-{pixels}.png")
