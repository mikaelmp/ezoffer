// PDF Parser utility for extracting text from PDF resumes

import * as pdfjsLib from 'pdfjs-dist';

// Set worker path
const workerSrc = chrome.runtime.getURL('pdf.worker.min.js');
pdfjsLib.GlobalWorkerOptions.workerSrc = workerSrc;

export async function parsePDF(file) {
    try {
        const arrayBuffer = await file.arrayBuffer();
        const pdf = await pdfjsLib.getDocument({ data: arrayBuffer }).promise;
        
        let fullText = '';
        for (let i = 1; i <= pdf.numPages; i++) {
            const page = await pdf.getPage(i);
            const textContent = await page.getTextContent();
            const pageText = textContent.items.map(item => item.str).join(' ');
            fullText += pageText + '\n';
        }
        
        const parsedData = extractStructuredData(fullText);
        
        return { success: true, data: parsedData };
    } catch (error) {
        console.error('PDF parsing error:', error);
        return { success: false, error: error.message };
    }
}

function extractStructuredData(text) {
    const workExperience = extractWorkExperience(text);
    const education = extractEducation(text);
    const skills = extractSkills(text);
    
    return {
        raw_text: text,
        full_name: extractName(text),
        email: extractEmail(text),
        phone: extractPhone(text),
        address: extractAddress(text),
        city: extractCity(text),
        state: extractState(text),
        zip_code: extractZipCode(text),
        country: extractCountry(text),
        linkedin: extractLinkedIn(text),
        github: extractGitHub(text),
        portfolio: extractPortfolio(text),
        experience: workExperience,
        education: education,
        summary: extractSummary(text),
        skills: skills,
        programming_languages: extractProgrammingLanguages(text),
        frameworks: extractFrameworks(text),
        databases: extractDatabases(text),
        cloud_platforms: extractCloudPlatforms(text),
        years_experience: extractYearsExperience(text)
    };
}

function extractName(text) {
    const lines = text.split('\n').filter(line => line.trim());
    if (lines.length > 0) {
        const firstLine = lines[0].trim();
        const words = firstLine.split(/\s+/);
        if (words.length >= 2 && words.length <= 4 && /^[A-Z]/.test(firstLine)) {
            return firstLine;
        }
    }
    return '';
}

function extractEmail(text) {
    const emailRegex = /([a-zA-Z0-9._-]+@[a-zA-Z0-9._-]+\.[a-zA-Z0-9_-]+)/gi;
    const match = text.match(emailRegex);
    return match ? match[0] : '';
}

function extractPhone(text) {
    const phoneRegex = /(\+?\d{1,3}[-.\s]?)?\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}/g;
    const match = text.match(phoneRegex);
    return match ? match[0] : '';
}

function extractAddress(text) {
    // Look for street address pattern
    const lines = text.split('\n').slice(0, 10);
    for (const line of lines) {
        // Match street address patterns like "123 Main St" or "456 Oak Avenue"
        if (line.match(/\d+\s+[A-Za-z\s]+(Street|St|Avenue|Ave|Road|Rd|Drive|Dr|Lane|Ln|Boulevard|Blvd|Way|Court|Ct)/i)) {
            return line.trim();
        }
    }
    return '';
}

function extractCity(text) {
    // Look for City, State pattern
    const cityStateRegex = /([A-Z][a-z]+(?:\s+[A-Z][a-z]+)*),\s*([A-Z]{2})/;
    const match = text.match(cityStateRegex);
    return match ? match[1].trim() : '';
}

function extractState(text) {
    // Look for City, State pattern
    const cityStateRegex = /([A-Z][a-z]+(?:\s+[A-Z][a-z]+)*),\s*([A-Z]{2})/;
    const match = text.match(cityStateRegex);
    return match ? match[2].trim() : '';
}

function extractZipCode(text) {
    // Match US ZIP codes (5 digits or 5+4 format)
    const zipRegex = /\b\d{5}(-\d{4})?\b/;
    const match = text.match(zipRegex);
    return match ? match[0] : '';
}

function extractCountry(text) {
    // Look for common country patterns
    const countries = ['USA', 'United States', 'Canada', 'UK', 'United Kingdom'];
    for (const country of countries) {
        if (text.includes(country)) {
            return country === 'USA' || country === 'United States' ? 'United States' : country;
        }
    }
    return '';
}

function extractLinkedIn(text) {
    const linkedinRegex = /(https?:\/\/)?(www\.)?linkedin\.com\/in\/[a-zA-Z0-9_-]+/gi;
    const match = text.match(linkedinRegex);
    return match ? match[0] : '';
}

function extractGitHub(text) {
    const githubRegex = /(https?:\/\/)?(www\.)?github\.com\/[a-zA-Z0-9_-]+/gi;
    const match = text.match(githubRegex);
    return match ? match[0] : '';
}

function extractPortfolio(text) {
    const portfolioRegex = /(https?:\/\/)?([a-zA-Z0-9_-]+\.(dev|com|io|net))/gi;
    const matches = text.match(portfolioRegex);
    if (matches) {
        const filtered = matches.filter(url => 
            !url.includes('linkedin') && !url.includes('github') &&
            !url.includes('gmail') && !url.includes('example')
        );
        return filtered.length > 0 ? filtered[0] : '';
    }
    return '';
}

function extractWorkExperience(text) {
    const experiences = [];
    const expSection = text.match(/EXPERIENCE(.+?)(?=EDUCATION|PROJECTS|CERTIFICATIONS|SKILLS|$)/is);
    
    if (expSection) {
        const experienceText = expSection[1];
        // Split by common company/title patterns
        const lines = experienceText.split('\n').filter(l => l.trim());
        
        let currentExp = null;
        for (let i = 0; i < lines.length; i++) {
            const line = lines[i].trim();
            
            // Look for company — title pattern or title at company pattern
            if (line.includes('—') || line.includes('–') || line.includes('|')) {
                if (currentExp) {
                    experiences.push(currentExp);
                }
                
                const parts = line.split(/[—–|]/);
                currentExp = {
                    company: parts[0]?.trim() || '',
                    title: parts[1]?.trim() || '',
                    start_date: '',
                    end_date: '',
                    current: false,
                    responsibilities: []
                };
            } else if (line.match(/\d{4}/) && currentExp) {
                // Extract dates
                const dateMatch = line.match(/(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec|\d{4}).*?(\d{4}|Present)/i);
                if (dateMatch) {
                    currentExp.start_date = dateMatch[0].split(/[-–—to]/i)[0]?.trim() || '';
                    currentExp.end_date = dateMatch[0].split(/[-–—to]/i)[1]?.trim() || 'Present';
                    currentExp.current = currentExp.end_date.toLowerCase().includes('present');
                }
            } else if (line.match(/^[•·\-\*]/) && currentExp) {
                // Responsibility bullet point
                const responsibility = line.replace(/^[•·\-\*]\s*/, '').trim();
                if (responsibility.length > 10) {
                    currentExp.responsibilities.push(responsibility);
                }
            }
        }
        
        if (currentExp) {
            experiences.push(currentExp);
        }
    }
    
    return experiences.length > 0 ? experiences : [];
}

function extractEducation(text) {
    const educations = [];
    const eduSection = text.match(/EDUCATION(.+?)(?=WORK|EXPERIENCE|PROJECTS|CERTIFICATIONS|SKILLS|$)/is);
    
    if (eduSection) {
        const eduText = eduSection[1];
        const lines = eduText.split('\n').filter(l => l.trim());
        
        let currentEdu = null;
        for (const line of lines) {
            // University/College name
            if (line.match(/University|College|Institute|School/i) && line.length < 100) {
                if (currentEdu) {
                    educations.push(currentEdu);
                }
                currentEdu = {
                    school: line.trim(),
                    degree: '',
                    field: '',
                    year: ''
                };
            } else if (currentEdu) {
                // Degree
                const degreeMatch = line.match(/(Bachelor|Master|PhD|Associate|B\.S\.|M\.S\.|B\.A\.|M\.A\.|BSc|MSc|BA|MA)/i);
                if (degreeMatch) {
                    currentEdu.degree = line.trim();
                    
                    // Extract field/major
                    const majorMatch = line.match(/(?:in|of)\s+([A-Z][a-z\s&]+)/i);
                    if (majorMatch) {
                        currentEdu.field = majorMatch[1].trim();
                    }
                }
                
                // Year
                const yearMatch = line.match(/\b(19|20)\d{2}\b/);
                if (yearMatch) {
                    currentEdu.year = yearMatch[0];
                }
            }
        }
        
        if (currentEdu) {
            educations.push(currentEdu);
        }
    }
    
    return educations.length > 0 ? educations : [];
}

function extractYearsExperience(text) {
    const experienceRegex = /(\d+)\+?\s*years?/i;
    const match = text.match(experienceRegex);
    if (match) {
        const years = parseInt(match[1]);
        if (years <= 2) return '0-2';
        if (years <= 5) return '3-5';
        if (years <= 10) return '6-10';
        return '10+';
    }
    return '';
}

function extractProgrammingLanguages(text) {
    const languages = ['Python', 'Java', 'JavaScript', 'Go', 'C++', 'C#', 'Ruby', 'PHP', 'Swift', 'Kotlin', 'Rust', 'TypeScript', 'SQL', 'Bash'];
    const found = languages.filter(lang => text.includes(lang));
    return found.join(', ');
}

function extractFrameworks(text) {
    const frameworks = ['React', 'Angular', 'Vue', 'Django', 'FastAPI', 'Flask', 'Spring', 'Node.js', 'Express', 'Kubernetes', 'Docker', 'Terraform', 'Kafka', 'Redis', 'gRPC', 'Celery'];
    const found = frameworks.filter(fw => text.includes(fw));
    return found.join(', ');
}

function extractDatabases(text) {
    const databases = ['PostgreSQL', 'MySQL', 'MongoDB', 'Redis', 'Cassandra', 'DynamoDB', 'BigQuery', 'Oracle', 'SQL Server', 'RDS'];
    const found = databases.filter(db => text.includes(db));
    return found.join(', ');
}

function extractCloudPlatforms(text) {
    const found = [];
    if (text.includes('AWS') || text.includes('Amazon Web Services')) found.push('AWS');
    if (text.includes('GCP') || text.includes('Google Cloud')) found.push('GCP');
    if (text.includes('Azure')) found.push('Azure');
    return found.join(', ');
}

function extractSkills(text) {
    const skillsSection = text.match(/SKILLS?:?(.+?)(?=(EXPERIENCE|EDUCATION|PROJECTS|\n\n))/is);
    if (skillsSection) {
        const skillsText = skillsSection[1];
        const skills = skillsText.split(/[,•·\n]/)
            .map(s => s.trim())
            .filter(s => s.length > 0 && s.length < 50);
        return skills.slice(0, 20);
    }
    return [];
}

function extractSummary(text) {
    const summaryRegex = /(SUMMARY|OBJECTIVE|PROFILE):?(.+?)(?=(EXPERIENCE|EDUCATION|SKILLS|\n\n))/is;
    const match = text.match(summaryRegex);
    if (match && match[2]) {
        return match[2].trim().substring(0, 500);
    }
    return '';
}

export default {
    parsePDF,
    extractStructuredData
};
