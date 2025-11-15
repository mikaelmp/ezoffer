const sharp = require('sharp');
const path = require('path');

const sizes = [16, 48, 128];
const color = { r: 139, g: 92, b: 246 }; // Purple

async function generateIcons() {
  for (const size of sizes) {
    const svg = `
      <svg width="${size}" height="${size}" xmlns="http://www.w3.org/2000/svg">
        <defs>
          <linearGradient id="grad" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" style="stop-color:rgb(139,92,246);stop-opacity:1" />
            <stop offset="100%" style="stop-color:rgb(59,130,246);stop-opacity:1" />
          </linearGradient>
        </defs>
        <circle cx="${size/2}" cy="${size/2}" r="${size/2}" fill="url(#grad)" />
      </svg>
    `;
    
    await sharp(Buffer.from(svg))
      .png()
      .toFile(path.join(__dirname, 'dist', 'icons', `icon${size}.png`));
    
    console.log(`Created icon${size}.png`);
  }
}

generateIcons().then(() => console.log('All icons created successfully!'));
