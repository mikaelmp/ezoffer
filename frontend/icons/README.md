# Extension Icons

This folder should contain the extension icons in the following sizes:

- `icon16.png` - 16x16 pixels (toolbar icon)
- `icon48.png` - 48x48 pixels (extensions page)
- `icon128.png` - 128x128 pixels (Chrome Web Store)

## Creating Icons

### Option 1: Use a Design Tool
- Figma, Sketch, or Adobe Illustrator
- Design a logo with your brand colors
- Export in the required sizes

### Option 2: Use Online Tools
- [Favicon Generator](https://favicon.io/)
- [Icon Generator](https://www.ionos.com/tools/favicon-generator)

### Option 3: Use Placeholder Icons (Quick Start)

For rapid prototyping, you can use simple colored squares with text:

**Using ImageMagick (if installed):**
```bash
# Create simple placeholder icons
convert -size 16x16 xc:#667eea -pointsize 10 -fill white -gravity center -annotate +0+0 "EZ" icon16.png
convert -size 48x48 xc:#667eea -pointsize 30 -fill white -gravity center -annotate +0+0 "EZ" icon48.png
convert -size 128x128 xc:#667eea -pointsize 80 -fill white -gravity center -annotate +0+0 "EZ" icon128.png
```

**Or use online tools:**
1. Go to https://www.canva.com/
2. Create a new design with custom dimensions
3. Add a gradient background (#667eea to #764ba2)
4. Add "EZ" text in white
5. Download as PNG

## Design Guidelines

### Recommended Style
- **Colors**: Use gradient from #667eea to #764ba2 (matches sidebar header)
- **Text**: "EZ" or "EZO" in white, bold font
- **Icon**: Simple, recognizable at small sizes
- **Background**: Rounded corners for modern look

### Chrome Web Store Guidelines
- Must be square PNG files
- No padding around the icon
- Clear and recognizable at all sizes
- Consistent branding across sizes

## Temporary Workaround

If you don't have icons yet, the extension will still work but may show a default puzzle piece icon. The icons are not required for development/testing.

You can add icons later before publishing to the Chrome Web Store.
