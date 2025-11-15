# Frontend - EZOffer Chrome Extension

Chrome extension providing a sidebar interface for managing and autofilling job applications.

## Features

- **Sidebar UI**: Right-side panel that slides in/out
- **Home Dashboard**: View stats, recent jobs, and resumes
- **Autofill**: Automatically detect and fill job application forms
- **Multi-environment builds**: Local, staging, and production

## Prerequisites

- Node.js 16+ and npm
- Chrome browser (for testing)

## Quick Start

### 1. Install Dependencies

```bash
npm install
```

### 2. Build Extension

```bash
# Development build (localhost:8080)
npm run build:dev

# Staging build
npm run build:staging

# Production build
npm run build:prod

# Watch mode (auto-rebuild on changes)
npm run watch
```

### 3. Load in Chrome

1. Open Chrome and go to `chrome://extensions/`
2. Enable "Developer mode" (top right)
3. Click "Load unpacked"
4. Select the `dist/` folder

### 4. Use Extension

- Click the EZOffer toolbar icon to toggle sidebar
- Or use keyboard shortcut: `Ctrl+Shift+J` (Windows) or `Cmd+Shift+J` (Mac)

## Project Structure

```
frontend/
├── src/
│   ├── background.js        # Background service worker
│   ├── content.js           # Content script (sidebar injection)
│   ├── sidebar.html         # Sidebar UI
│   ├── sidebar.css          # Sidebar styles
│   └── sidebar.js           # Sidebar logic
├── icons/                   # Extension icons (16x16, 48x48, 128x128)
├── dist/                    # Built extension (generated)
├── manifest.json            # Chrome extension manifest
├── package.json             # Node dependencies
└── webpack.config.js        # Build configuration
```

## Development

### Environment Variables

Webpack injects environment-specific variables at build time:

- `process.env.API_URL`: Backend API URL
  - Dev: `http://localhost:8080`
  - Staging: `https://staging-api.example.com`
  - Prod: `https://api.example.com`

- `process.env.ENVIRONMENT`: Current environment name

### File Descriptions

**background.js**
- Background service worker
- Handles toolbar button clicks
- Manages sidebar visibility state
- Listens for keyboard shortcuts

**content.js**
- Injected into all web pages
- Creates and manages sidebar iframe
- Detects form fields on current page
- Applies autofill data to form fields
- Communicates with sidebar via `postMessage`

**sidebar.html/css/js**
- Sidebar user interface
- Pages: Home, Autofill, Jobs, Resumes
- Calls backend API endpoints
- Renders user data, stats, jobs, resumes
- Manages autofill flow

### Adding Icons

Create icons in these sizes and place in `icons/` folder:
- `icon16.png` - 16x16 (toolbar)
- `icon48.png` - 48x48 (extensions page)
- `icon128.png` - 128x128 (Chrome Web Store)

Or use placeholder text icons temporarily.

### Hot Reload

When using `npm run watch`, changes to source files will auto-rebuild.

To reload extension in Chrome:
1. Go to `chrome://extensions/`
2. Click the refresh icon on the EZOffer card

Or install an extension auto-reloader for development.

## API Integration

### Endpoints Used

**GET /api/v1/home**
- Loads user dashboard data
- Called on sidebar open and refresh

**POST /api/v1/autofill**
- Sends detected form fields
- Receives autofill suggestions
- Applied to page by content script

See [API Documentation](../docs/http_api_design.md) for details.

## Debugging

### Console Logs

- **Background script**: Right-click extension icon → "Inspect" → "Service Worker"
- **Content script**: Regular page DevTools → Console
- **Sidebar**: Right-click sidebar → Inspect

### Common Issues

**Sidebar doesn't appear**
- Check background script console for errors
- Verify content script loaded (check page console)
- Try reloading extension

**API calls fail**
- Check backend is running (`http://localhost:8080`)
- Check CORS configuration in backend
- Verify API_URL in sidebar.js console log

**Autofill doesn't work**
- Check if form fields detected (sidebar console)
- Verify field selectors match page structure
- Check content script console for errors

## Build for Production

1. Update `manifest.json` with correct permissions and URLs
2. Build production version:
   ```bash
   npm run build:prod
   ```
3. Test thoroughly in Chrome
4. Create ZIP of `dist/` folder
5. Upload to Chrome Web Store

## Permissions

Current permissions in `manifest.json`:

- `activeTab`: Access current page for form detection
- `storage`: Store user preferences and session
- `identity`: Google OAuth login (future)
- `host_permissions`: Allow API calls to backend

## Future Enhancements

- [ ] Google OAuth login flow
- [ ] Jobs management page (list, add, update, delete)
- [ ] Resumes management page (upload, view, delete)
- [ ] Settings page
- [ ] Dark mode
- [ ] Notification system
- [ ] Form field highlighting
- [ ] Undo autofill action

## License

MIT
