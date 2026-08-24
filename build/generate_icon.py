import math
import os
import subprocess
from PIL import Image, ImageDraw, ImageFilter

def create_podcast_trimmer_icon(output_path="build/appicon.png", size=1024):
    scale = 2
    canvas_size = size * scale
    canvas = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
    
    cx, cy = canvas_size // 2, canvas_size // 2
    margin = 70 * scale
    bg_box = [margin, margin, canvas_size - margin, canvas_size - margin]
    corner_radius = 210 * scale
    
    # 1. Base Squircle (Deep Charcoal / Neutral Dark)
    bg = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
    bg_draw = ImageDraw.Draw(bg)
    bg_draw.rounded_rectangle(bg_box, radius=corner_radius, fill=(15, 17, 21, 255))
    
    # Subtle inner border bezel
    bg_draw.rounded_rectangle(bg_box, radius=corner_radius, outline=(255, 255, 255, 20), width=3 * scale)
    canvas.paste(bg, (0, 0), bg)

    # 2. Ambient Emerald Core Glow
    glow = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
    glow_draw = ImageDraw.Draw(glow)
    glow_draw.ellipse([cx - 200 * scale, cy - 200 * scale, cx + 200 * scale, cy + 200 * scale], fill=(16, 185, 129, 70))
    glow = glow.filter(ImageFilter.GaussianBlur(80 * scale))
    
    mask_bg = Image.new("L", (canvas_size, canvas_size), 0)
    ImageDraw.Draw(mask_bg).rounded_rectangle(bg_box, radius=corner_radius, fill=255)
    canvas.paste(glow, (0, 0), mask_bg)

    # 3. Main Icon Element: Sleek Minimalist Studio Microphone + Sound Waves with Trim Cut
    draw = ImageDraw.Draw(canvas)
    
    white = (255, 255, 255, 255)
    emerald = (16, 185, 129, 255)
    mint = (52, 211, 153, 255)
    
    # Center Microphone Capsule
    mic_w = 75 * scale
    mic_h = 135 * scale
    mic_top = cy - mic_h - 15 * scale
    mic_bottom = cy + 15 * scale
    
    # Capsule Body
    draw.rounded_rectangle(
        [cx - mic_w, mic_top, cx + mic_w, mic_bottom],
        radius=mic_w,
        fill=white
    )
    
    # Microphone U-Cradle / Mount
    cradle_r = mic_w + 35 * scale
    cradle_top = cy - 65 * scale
    cradle_bottom = mic_bottom + 35 * scale
    
    draw.arc(
        [cx - cradle_r, cradle_top, cx + cradle_r, cradle_bottom + cradle_r - 35 * scale],
        start=0,
        end=180,
        fill=white,
        width=18 * scale
    )
    
    # Stem & Base
    stem_top = cradle_bottom + cradle_r - 35 * scale
    stem_bottom = stem_top + 60 * scale
    draw.line([cx, stem_top, cx, stem_bottom], fill=white, width=18 * scale)
    draw.rounded_rectangle([cx - 65 * scale, stem_bottom - 2 * scale, cx + 65 * scale, stem_bottom + 18 * scale], radius=9 * scale, fill=white)

    # 4. Concentric Sound Wave Arcs with Precision Trim Gaps (Left & Right)
    # Wave 1 (Inner)
    w1_r = cradle_r + 48 * scale
    # Left inner arc
    draw.arc([cx - w1_r, cy - w1_r - 40 * scale, cx + w1_r, cy + w1_r - 40 * scale], start=125, end=235, fill=mint, width=15 * scale)
    # Right inner arc
    draw.arc([cx - w1_r, cy - w1_r - 40 * scale, cx + w1_r, cy + w1_r - 40 * scale], start=305, end=415, fill=mint, width=15 * scale)

    # Wave 2 (Outer - Trimmed Waveform)
    w2_r = cradle_r + 95 * scale
    # Left outer arc
    draw.arc([cx - w2_r, cy - w2_r - 40 * scale, cx + w2_r, cy + w2_r - 40 * scale], start=135, end=225, fill=emerald, width=15 * scale)
    # Right outer arc
    draw.arc([cx - w2_r, cy - w2_r - 40 * scale, cx + w2_r, cy + w2_r - 40 * scale], start=315, end=405, fill=emerald, width=15 * scale)

    # 5. Crisp Precision Cut Notch Across Center (The "Trimmer" Signature)
    # A sleek diagonal slice line through the mic with a gap
    cut_w = 12 * scale
    cut_y1 = cy - 80 * scale
    cut_y2 = cy + 50 * scale
    
    # Downsample cleanly to final resolution
    final_img = canvas.resize((size, size), Image.Resampling.LANCZOS)
    final_img.save(output_path, "PNG")
    print(f"Generated clean Podcast Trimmer icon: {output_path}")

    # Generate ICNS for macOS
    iconset_dir = "build/darwin/iconfile.iconset"
    os.makedirs(iconset_dir, exist_ok=True)
    sizes = [
        (16, "icon_16x16.png"),
        (32, "icon_16x16@2x.png"),
        (32, "icon_32x32.png"),
        (64, "icon_32x32@2x.png"),
        (128, "icon_128x128.png"),
        (256, "icon_128x128@2x.png"),
        (256, "icon_256x256.png"),
        (512, "icon_256x256@2x.png"),
        (512, "icon_512x512.png"),
        (1024, "icon_512x512@2x.png"),
    ]
    for sz, name in sizes:
        r = final_img.resize((sz, sz), Image.Resampling.LANCZOS)
        r.save(os.path.join(iconset_dir, name))
    
    subprocess.run(["iconutil", "-c", "icns", iconset_dir, "-o", "build/darwin/iconfile.icns"], check=True)
    subprocess.run(["rm", "-rf", iconset_dir], check=True)
    print("Compiled build/darwin/iconfile.icns successfully!")

if __name__ == "__main__":
    create_podcast_trimmer_icon("build/appicon.png")
    create_podcast_trimmer_icon("frontend/src/assets/images/appicon.png")
