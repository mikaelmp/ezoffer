// Background service worker for EZOffer extension

// Toggle sidebar state
let sidebarVisible = false;

// Listen for toolbar button click
chrome.action.onClicked.addListener((tab) => {
  toggleSidebar(tab.id);
});

// Listen for keyboard shortcut
chrome.commands.onCommand.addListener((command) => {
  if (command === 'toggle-sidebar') {
    chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
      if (tabs[0]) {
        toggleSidebar(tabs[0].id);
      }
    });
  }
});

// Toggle sidebar visibility
function toggleSidebar(tabId) {
  sidebarVisible = !sidebarVisible;
  
  chrome.tabs.sendMessage(tabId, {
    action: sidebarVisible ? 'showSidebar' : 'hideSidebar'
  });
}

// Listen for messages from content script or sidebar
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.action === 'sidebarClosed') {
    sidebarVisible = false;
  }
  
  return true;
});

console.log('EZOffer background service worker loaded');
