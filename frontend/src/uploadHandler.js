// Upload handler for resume uploads
import { parsePDF } from './pdfParser.js';

const API_URL = process.env.API_URL || 'http://localhost:8080';

export function setupUploadListeners() {
    const dropZone = document.getElementById('dropZone');
    const fileInput = document.getElementById('fileInput');
    const browseBtn = document.getElementById('browseBtn');
    const uploadAnotherBtn = document.getElementById('uploadAnotherBtn');
    const retryBtn = document.getElementById('retryBtn');

    // Browse button
    browseBtn?.addEventListener('click', () => {
        fileInput?.click();
    });

    // File input change
    fileInput?.addEventListener('change', (e) => {
        const file = e.target.files[0];
        if (file) {
            handleFileUpload(file);
        }
    });

    // Drag and drop
    dropZone?.addEventListener('dragover', (e) => {
        e.preventDefault();
        dropZone.classList.add('drag-over');
    });

    dropZone?.addEventListener('dragleave', () => {
        dropZone.classList.remove('drag-over');
    });

    dropZone?.addEventListener('drop', (e) => {
        e.preventDefault();
        dropZone.classList.remove('drag-over');
        
        const file = e.dataTransfer.files[0];
        if (file && file.type === 'application/pdf') {
            handleFileUpload(file);
        } else {
            showUploadError('Please upload a PDF file');
        }
    });

    // Upload another
    uploadAnotherBtn?.addEventListener('click', resetUploadForm);

    // Retry
    retryBtn?.addEventListener('click', resetUploadForm);
}

async function handleFileUpload(file) {
    console.log('Uploading file:', file.name);
    
    // Show progress
    showUploadProgress(file.name);
    
    try {
        // Step 1: Parse PDF (30%)
        updateProgress(30, 'Parsing PDF...');
        const parseResult = await parsePDF(file);
        
        if (!parseResult.success) {
            throw new Error(parseResult.error || 'Failed to parse PDF');
        }
        
        // Step 2: Extract data (60%)
        updateProgress(60, 'Extracting information...');
        const parsedData = parseResult.data;
        
        // Step 3: Upload to backend (90%)
        updateProgress(90, 'Uploading to server...');
        
        const response = await fetch(`${API_URL}/api/v1/resumes`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                name: file.name.replace('.pdf', ''),
                parsed_data: parsedData
            })
        });
        
        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error?.message || 'Upload failed');
        }
        
        const result = await response.json();
        
        // Step 4: Complete (100%)
        updateProgress(100, 'Complete!');
        
        setTimeout(() => {
            showUploadSuccess(result.resume, parsedData);
        }, 500);
        
    } catch (error) {
        console.error('Upload error:', error);
        showUploadError(error.message);
    }
}

function showUploadProgress(fileName) {
    document.getElementById('dropZone').classList.add('hidden');
    document.getElementById('uploadSuccess').classList.add('hidden');
    document.getElementById('uploadError').classList.add('hidden');
    
    const progressDiv = document.getElementById('uploadProgress');
    progressDiv.classList.remove('hidden');
    
    document.getElementById('uploadFileName').textContent = fileName;
    updateProgress(0, 'Starting...');
}

function updateProgress(percent, message) {
    const progressFill = document.getElementById('progressFill');
    const uploadStatus = document.getElementById('uploadStatus');
    const uploadMessage = document.getElementById('uploadMessage');
    
    if (progressFill) progressFill.style.width = `${percent}%`;
    if (uploadStatus) uploadStatus.textContent = `${percent}%`;
    if (uploadMessage) uploadMessage.textContent = message;
}

function showUploadSuccess(resume, parsedData) {
    document.getElementById('uploadProgress').classList.add('hidden');
    
    const successDiv = document.getElementById('uploadSuccess');
    successDiv.classList.remove('hidden');
    
    // Show extracted information
    const extractedInfo = document.getElementById('extractedInfo');
    extractedInfo.innerHTML = `
        <div class="info-item">
            <strong>Name:</strong> ${parsedData.full_name || 'Not found'}
        </div>
        <div class="info-item">
            <strong>Email:</strong> ${parsedData.email || 'Not found'}
        </div>
        <div class="info-item">
            <strong>Phone:</strong> ${parsedData.phone || 'Not found'}
        </div>
        ${parsedData.linkedin ? `<div class="info-item"><strong>LinkedIn:</strong> ${parsedData.linkedin}</div>` : ''}
        ${parsedData.skills && parsedData.skills.length > 0 ? `
            <div class="info-item">
                <strong>Skills:</strong> ${parsedData.skills.slice(0, 5).join(', ')}
                ${parsedData.skills.length > 5 ? ` (+${parsedData.skills.length - 5} more)` : ''}
            </div>
        ` : ''}
    `;
    
    document.getElementById('successMessage').textContent = 
        `${resume.name} has been uploaded and processed successfully!`;
}

function showUploadError(message) {
    document.getElementById('dropZone').classList.add('hidden');
    document.getElementById('uploadProgress').classList.add('hidden');
    document.getElementById('uploadSuccess').classList.add('hidden');
    
    const errorDiv = document.getElementById('uploadError');
    errorDiv.classList.remove('hidden');
    
    document.getElementById('uploadErrorText').textContent = message;
}

function resetUploadForm() {
    document.getElementById('dropZone').classList.remove('hidden');
    document.getElementById('uploadProgress').classList.add('hidden');
    document.getElementById('uploadSuccess').classList.add('hidden');
    document.getElementById('uploadError').classList.add('hidden');
    
    const fileInput = document.getElementById('fileInput');
    if (fileInput) fileInput.value = '';
}

export default {
    setupUploadListeners,
    handleFileUpload
};
