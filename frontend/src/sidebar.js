// Sidebar JavaScript for EZOffer extension
import { setupUploadListeners } from './uploadHandler.js';

// API Configuration
const API_URL = process.env.API_URL || 'http://localhost:8080';
console.log('EZOffer sidebar loaded. API URL:', API_URL);

// State
let currentPage = 'home';
let userData = null;
let selectedResumeId = null;
let detectedFields = [];

// Initialize sidebar
document.addEventListener('DOMContentLoaded', () => {
    setupEventListeners();
    setupUploadListeners(); // Setup upload page listeners
    loadHomePage();
});

// Setup event listeners
function setupEventListeners() {
    // Close button
    document.getElementById('closeBtn').addEventListener('click', closeSidebar);
    
    // Navigation buttons
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            const page = e.target.dataset.page;
            navigateToPage(page);
        });
    });
    
    // Refresh button
    document.getElementById('refreshBtn').addEventListener('click', () => {
        loadHomePage();
    });
    
    // Autofill button
    document.getElementById('autofillBtn').addEventListener('click', handleAutofill);
    
    // Resume select
    document.getElementById('resumeSelect').addEventListener('change', (e) => {
        selectedResumeId = e.target.value;
        document.getElementById('autofillBtn').disabled = !selectedResumeId;
    });
    
    // Listen for messages from content script
    window.addEventListener('message', handleContentMessage);
}

// Close sidebar
function closeSidebar() {
    window.parent.postMessage({
        source: 'ezoffer-sidebar',
        action: 'closeSidebar'
    }, '*');
}

// Navigate to page
function navigateToPage(page) {
    // Update navigation
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.page === page);
    });
    
    // Update pages
    document.querySelectorAll('.page').forEach(p => {
        p.classList.toggle('active', p.id === `${page}Page`);
    });
    
    currentPage = page;
    
    // Load page-specific data
    if (page === 'autofill') {
        loadAutofillPage();
    } else if (page === 'upload') {
        // Upload page is already set up
    }
}

// Load home page data
async function loadHomePage() {
    const spinner = document.getElementById('loadingSpinner');
    const content = document.getElementById('homeContent');
    const error = document.getElementById('errorMessage');
    const refreshBtn = document.getElementById('refreshBtn');
    
    // Show loading state
    spinner.classList.remove('hidden');
    content.classList.add('hidden');
    error.classList.add('hidden');
    refreshBtn.classList.add('spinning');
    
    try {
        const response = await fetch(`${API_URL}/api/v1/home`, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json'
                // TODO: Add Authorization header when auth is implemented
            }
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        if (!data.success) {
            throw new Error(data.message || 'Failed to load data');
        }
        
        userData = data;
        renderHomeData(data);
        
        // Hide loading, show content
        spinner.classList.add('hidden');
        content.classList.remove('hidden');
    } catch (err) {
        console.error('Failed to load home page:', err);
        
        // Show error
        spinner.classList.add('hidden');
        error.classList.remove('hidden');
        document.getElementById('errorText').textContent = 
            `Failed to load data: ${err.message}. Make sure the backend server is running.`;
    } finally {
        refreshBtn.classList.remove('spinning');
    }
}

// Render home page data
function renderHomeData(data) {
    // User info
    if (data.user) {
        document.getElementById('userName').textContent = data.user.name || 'User';
        document.getElementById('userEmail').textContent = data.user.email || '';
        
        const userPicture = document.getElementById('userPicture');
        if (data.user.picture) {
            userPicture.src = data.user.picture;
            userPicture.style.display = 'block';
        } else {
            userPicture.style.display = 'none';
        }
    }
    
    // Stats
    if (data.stats) {
        document.getElementById('jobsApplied').textContent = data.stats.jobs_applied || 0;
        document.getElementById('jobsSaved').textContent = data.stats.jobs_saved || 0;
        document.getElementById('resumesCount').textContent = data.stats.resumes_count || 0;
    }
    
    // Recent jobs
    const jobsList = document.getElementById('recentJobsList');
    jobsList.innerHTML = '';
    
    if (data.recent_jobs && data.recent_jobs.length > 0) {
        data.recent_jobs.forEach(job => {
            const jobItem = createJobItem(job);
            jobsList.appendChild(jobItem);
        });
    } else {
        jobsList.innerHTML = '<p class="placeholder-text">No jobs yet</p>';
    }
    
    // Resumes
    const resumesList = document.getElementById('resumesList');
    resumesList.innerHTML = '';
    
    if (data.resumes && data.resumes.length > 0) {
        data.resumes.forEach(resume => {
            const resumeItem = createResumeItem(resume);
            resumesList.appendChild(resumeItem);
        });
    } else {
        resumesList.innerHTML = '<p class="placeholder-text">No resumes uploaded</p>';
    }
}

// Create job item element
function createJobItem(job) {
    const div = document.createElement('div');
    div.className = 'job-item';
    
    const date = job.applied_at ? new Date(job.applied_at) : 
                 job.saved_at ? new Date(job.saved_at) : null;
    const dateStr = date ? date.toLocaleDateString() : '';
    
    div.innerHTML = `
        <div class="job-company">${escapeHtml(job.company)}</div>
        <div class="job-position">${escapeHtml(job.position)}</div>
        <div class="job-meta">
            <span class="job-status ${job.status}">${job.status}</span>
            ${dateStr ? `<span class="job-date">${dateStr}</span>` : ''}
        </div>
    `;
    
    return div;
}

// Create resume item element
function createResumeItem(resume) {
    const div = document.createElement('div');
    div.className = 'resume-item';
    
    const date = resume.last_modified ? new Date(resume.last_modified) : null;
    const dateStr = date ? date.toLocaleDateString() : '';
    
    div.innerHTML = `
        <div class="resume-name">${escapeHtml(resume.name)}</div>
        ${dateStr ? `<div class="resume-date">Modified: ${dateStr}</div>` : ''}
    `;
    
    return div;
}

// Load autofill page
function loadAutofillPage() {
    // Populate resume select
    const resumeSelect = document.getElementById('resumeSelect');
    resumeSelect.innerHTML = '<option value="">Select a resume...</option>';
    
    if (userData && userData.resumes && userData.resumes.length > 0) {
        userData.resumes.forEach(resume => {
            const option = document.createElement('option');
            option.value = resume.id;
            option.textContent = resume.name;
            resumeSelect.appendChild(option);
        });
        
        // Enable autofill button if resume selected
        document.getElementById('autofillBtn').disabled = !selectedResumeId;
    } else {
        resumeSelect.innerHTML = '<option value="">No resumes available</option>';
        document.getElementById('autofillBtn').disabled = true;
    }
}

// Handle autofill button click
async function handleAutofill() {
    if (!selectedResumeId) {
        alert('Please select a resume first');
        return;
    }
    
    const spinner = document.getElementById('autofillSpinner');
    const resultsDiv = document.getElementById('autofillResults');
    const autofillBtn = document.getElementById('autofillBtn');
    
    // Request field detection from content script
    window.parent.postMessage({
        source: 'ezoffer-sidebar',
        action: 'detectFields'
    }, '*');
    
    // Show loading state
    spinner.classList.remove('hidden');
    resultsDiv.classList.add('hidden');
    autofillBtn.disabled = true;
    
    // Wait for fields to be detected (handled in handleContentMessage)
}

// Handle messages from content script
function handleContentMessage(event) {
    if (event.data.source === 'ezoffer-content') {
        if (event.data.action === 'fieldsDetected') {
            detectedFields = event.data.fields;
            const pageUrl = event.data.page_url;
            
            // Call autofill API
            callAutofillAPI(pageUrl, detectedFields);
        }
    }
}

// Call autofill API
async function callAutofillAPI(pageUrl, fields) {
    const spinner = document.getElementById('autofillSpinner');
    const resultsDiv = document.getElementById('autofillResults');
    const autofillBtn = document.getElementById('autofillBtn');
    
    try {
        const response = await fetch(`${API_URL}/api/v1/autofill`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
                // TODO: Add Authorization header when auth is implemented
            },
            body: JSON.stringify({
                page_url: pageUrl,
                fields: fields,
                resume_id: selectedResumeId
            })
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        if (!data.success) {
            throw new Error(data.message || 'Autofill failed');
        }
        
        // Display results
        renderAutofillResults(data);
        
        // Apply autofill to page
        applyAutofill(data);
        
        // Hide loading, show results
        spinner.classList.add('hidden');
        resultsDiv.classList.remove('hidden');
    } catch (err) {
        console.error('Autofill failed:', err);
        alert(`Autofill failed: ${err.message}`);
        spinner.classList.add('hidden');
    } finally {
        autofillBtn.disabled = false;
    }
}

// Render autofill results
function renderAutofillResults(data) {
    const fieldsList = document.getElementById('filledFieldsList');
    fieldsList.innerHTML = '';
    
    if (data.filled_fields && data.filled_fields.length > 0) {
        data.filled_fields.forEach(field => {
            const fieldItem = createFilledFieldItem(field);
            fieldsList.appendChild(fieldItem);
        });
    } else {
        fieldsList.innerHTML = '<p class="placeholder-text">No fields detected</p>';
    }
}

// Create filled field item element
function createFilledFieldItem(field) {
    const div = document.createElement('div');
    div.className = 'filled-field-item';
    div.dataset.fieldId = field.field_id;
    
    const confidenceClass = 
        field.confidence >= 0.9 ? 'high' :
        field.confidence >= 0.7 ? 'medium' : 'low';
    
    const confidencePercent = Math.round(field.confidence * 100);
    
    div.innerHTML = `
        <div class="field-label">${escapeHtml(field.field_id)}</div>
        <div class="field-value">${escapeHtml(truncate(field.suggested_value, 100))}</div>
        <div class="field-meta">
            <span class="confidence-badge ${confidenceClass}">${confidencePercent}% confidence</span>
            <span class="source-badge">Source: ${escapeHtml(field.source)}</span>
        </div>
        <button class="reject-btn" onclick="rejectField('${field.field_id}')">Reject</button>
    `;
    
    return div;
}

// Reject a filled field
window.rejectField = function(fieldId) {
    const fieldItem = document.querySelector(`[data-field-id="${fieldId}"]`);
    if (fieldItem) {
        fieldItem.classList.add('rejected');
        // Could also remove from autofill data here
    }
};

// Apply autofill to page
function applyAutofill(data) {
    // Send autofill data to content script
    window.parent.postMessage({
        source: 'ezoffer-sidebar',
        action: 'autofillPage',
        data: data
    }, '*');
}

// Utility: Escape HTML
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Utility: Truncate text
function truncate(text, maxLength) {
    if (text.length <= maxLength) return text;
    return text.substring(0, maxLength) + '...';
}

console.log('EZOffer sidebar initialized');
