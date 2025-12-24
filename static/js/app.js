// API Base URL
const API_BASE = '/api';

// Fetch all students
async function fetchStudents() {
    const response = await fetch(`${API_BASE}/students`);
    if (!response.ok) {
        throw new Error('Failed to fetch students');
    }
    return await response.json();
}

// Fetch single student by ID
async function fetchStudent(id) {
    const response = await fetch(`${API_BASE}/students/${id}`);
    if (!response.ok) {
        throw new Error('Failed to fetch student');
    }
    return await response.json();
}

// Create new student
async function createStudent(studentData) {
    const response = await fetch(`${API_BASE}/students`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(studentData),
    });
    
    if (!response.ok) {
        const error = await response.text();
        throw new Error(error || 'Failed to create student');
    }
    
    return await response.json();
}

// Update student
async function updateStudent(id, studentData) {
    const response = await fetch(`${API_BASE}/students/${id}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(studentData),
    });
    
    if (!response.ok) {
        const error = await response.text();
        throw new Error(error || 'Failed to update student');
    }
    
    return await response.json();
}

// Delete student
async function removeStudent(id) {
    const response = await fetch(`${API_BASE}/students/${id}`, {
        method: 'DELETE',
    });
    
    if (!response.ok) {
        const error = await response.text();
        throw new Error(error || 'Failed to delete student');
    }
}

// Fetch statistics
async function fetchStats() {
    const response = await fetch(`${API_BASE}/stats`);
    if (!response.ok) {
        throw new Error('Failed to fetch statistics');
    }
    return await response.json();
}

// Utility: Format date
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('id-ID', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
    });
}

// Utility: Validate email
function isValidEmail(email) {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
}

// Utility: Show notification
function showNotification(message, type = 'info') {
    const notification = document.createElement('div');
    notification.className = `alert alert-${type}`;
    notification.textContent = message;
    notification.style.position = 'fixed';
    notification.style.top = '20px';
    notification.style.right = '20px';
    notification.style.zIndex = '1000';
    notification.style.minWidth = '300px';
    
    document.body.appendChild(notification);
    
    setTimeout(() => {
        notification.style.opacity = '0';
        setTimeout(() => notification.remove(), 300);
    }, 3000);
}

// Export functions for use in HTML files
window.fetchStudents = fetchStudents;
window.fetchStudent = fetchStudent;
window.createStudent = createStudent;
window.updateStudent = updateStudent;
window.removeStudent = removeStudent;
window.fetchStats = fetchStats;
window.formatDate = formatDate;
window.isValidEmail = isValidEmail;
window.showNotification = showNotification;
