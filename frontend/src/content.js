// Content script for EZOffer extension
// Injects sidebar iframe into web pages

const SIDEBAR_ID = 'ezoffer-sidebar-container';
const SIDEBAR_WIDTH = '400px';

// Inject sidebar when message received
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.action === 'showSidebar') {
    showSidebar();
  } else if (request.action === 'hideSidebar') {
    hideSidebar();
  }
});

// Create and show sidebar
function showSidebar() {
  // Check if sidebar already exists
  let container = document.getElementById(SIDEBAR_ID);
  
  if (!container) {
    // Create container
    container = document.createElement('div');
    container.id = SIDEBAR_ID;
    container.style.cssText = `
      position: fixed;
      top: 0;
      right: 0;
      width: ${SIDEBAR_WIDTH};
      height: 100vh;
      z-index: 2147483647;
      box-shadow: -2px 0 8px rgba(0, 0, 0, 0.1);
      transform: translateX(100%);
      transition: transform 0.3s ease-in-out;
    `;
    
    // Create iframe
    const iframe = document.createElement('iframe');
    iframe.src = chrome.runtime.getURL('sidebar.html');
    iframe.style.cssText = `
      width: 100%;
      height: 100%;
      border: none;
      display: block;
    `;
    
    container.appendChild(iframe);
    document.body.appendChild(container);
    
    // Trigger animation after a brief delay
    setTimeout(() => {
      container.style.transform = 'translateX(0)';
    }, 10);
  } else {
    // Show existing sidebar
    container.style.display = 'block';
    setTimeout(() => {
      container.style.transform = 'translateX(0)';
    }, 10);
  }
}

// Hide sidebar
function hideSidebar() {
  const container = document.getElementById(SIDEBAR_ID);
  
  if (container) {
    container.style.transform = 'translateX(100%)';
    
    // Remove from DOM after animation
    setTimeout(() => {
      container.style.display = 'none';
    }, 300);
  }
}

// Listen for messages from sidebar iframe
window.addEventListener('message', (event) => {
  // Verify message is from our extension
  if (event.data.source === 'ezoffer-sidebar') {
    if (event.data.action === 'closeSidebar') {
      hideSidebar();
      chrome.runtime.sendMessage({ action: 'sidebarClosed' });
    } else if (event.data.action === 'autofillPage') {
      // Handle autofill action
      autofillCurrentPage(event.data.data);
    }
  }
});

// Autofill current page with provided data
function autofillCurrentPage(data) {
  console.log('Autofilling page with data:', data);
  
  // Iterate through filled fields and populate them
  if (data.filled_fields) {
    data.filled_fields.forEach(field => {
      const element = document.querySelector(`[id="${field.field_id}"]`) ||
                     document.querySelector(`[name="${field.field_id}"]`);
      
      if (element) {
        // Set value based on element type
        if (element.tagName === 'INPUT' || element.tagName === 'TEXTAREA') {
          element.value = field.suggested_value;
          
          // Trigger change event
          element.dispatchEvent(new Event('input', { bubbles: true }));
          element.dispatchEvent(new Event('change', { bubbles: true }));
          
          // Visual feedback
          element.style.backgroundColor = '#e8f5e9';
          setTimeout(() => {
            element.style.backgroundColor = '';
          }, 2000);
        } else if (element.tagName === 'SELECT') {
          // Find matching option
          for (let option of element.options) {
            if (option.value === field.suggested_value || option.text === field.suggested_value) {
              element.value = option.value;
              element.dispatchEvent(new Event('change', { bubbles: true }));
              break;
            }
          }
        }
      }
    });
  }
}

// Detect form fields on the page (for autofill feature)
function detectFormFields() {
  const fields = [];
  
  // Find all input, textarea, and select elements
  const elements = document.querySelectorAll('input, textarea, select');
  
  elements.forEach((element, index) => {
    // Skip hidden and submit buttons
    if (element.type === 'hidden' || element.type === 'submit' || element.type === 'button') {
      return;
    }
    
    // Get field information
    const field = {
      field_id: element.id || element.name || `field_${index}`,
      field_name: element.name || element.id || '',
      field_type: element.type || element.tagName.toLowerCase(),
      field_label: getFieldLabel(element),
      current_value: element.value || '',
      xpath: getXPath(element)
    };
    
    // Add options for select elements
    if (element.tagName === 'SELECT') {
      field.options = Array.from(element.options).map(opt => opt.value || opt.text);
    }
    
    // Add accepted types for file inputs
    if (element.type === 'file') {
      field.accepted_types = element.accept ? element.accept.split(',').map(t => t.trim()) : [];
    }
    
    fields.push(field);
  });
  
  return fields;
}

// Get label text for a form field
function getFieldLabel(element) {
  // Try to find associated label
  if (element.id) {
    const label = document.querySelector(`label[for="${element.id}"]`);
    if (label) return label.textContent.trim();
  }
  
  // Try parent label
  const parentLabel = element.closest('label');
  if (parentLabel) return parentLabel.textContent.trim();
  
  // Try placeholder
  if (element.placeholder) return element.placeholder;
  
  // Try aria-label
  if (element.getAttribute('aria-label')) return element.getAttribute('aria-label');
  
  return '';
}

// Get XPath for an element
function getXPath(element) {
  if (element.id) {
    return `//*[@id="${element.id}"]`;
  }
  
  const parts = [];
  while (element && element.nodeType === Node.ELEMENT_NODE) {
    let index = 0;
    let sibling = element.previousSibling;
    
    while (sibling) {
      if (sibling.nodeType === Node.ELEMENT_NODE && sibling.tagName === element.tagName) {
        index++;
      }
      sibling = sibling.previousSibling;
    }
    
    const tagName = element.tagName.toLowerCase();
    const pathIndex = index ? `[${index + 1}]` : '';
    parts.unshift(tagName + pathIndex);
    
    element = element.parentNode;
  }
  
  return parts.length ? '/' + parts.join('/') : '';
}

// Expose function to sidebar for getting form fields
window.addEventListener('message', (event) => {
  if (event.data.source === 'ezoffer-sidebar' && event.data.action === 'detectFields') {
    const fields = detectFormFields();
    
    // Send back to sidebar
    const iframe = document.querySelector(`#${SIDEBAR_ID} iframe`);
    if (iframe && iframe.contentWindow) {
      iframe.contentWindow.postMessage({
        source: 'ezoffer-content',
        action: 'fieldsDetected',
        fields: fields,
        page_url: window.location.href
      }, '*');
    }
  }
});

console.log('EZOffer content script loaded');
