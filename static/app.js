const API_BASE = '/api';

function getCurrentUser() {
    const userId = localStorage.getItem('userId');
    const userRole = localStorage.getItem('userRole');
    const userName = localStorage.getItem('userName');
    
    const publicPages = ['login.html', 'index.html'];
    const currentPage = window.location.pathname.split('/').pop();
    
    if (publicPages.includes(currentPage)) {
        if (userId) {
            return { id: parseInt(userId), role: userRole, name: userName };
        }
        return null;
    }
    
    if (!userId) {
        window.location.href = '/static/login.html';
        return null;
    }
    
    return { id: parseInt(userId), role: userRole, name: userName };
}

async function apiRequest(url, options = {}) {
    const user = getCurrentUser();
    
    const headers = {
        'Content-Type': 'application/json',
        'X-User-Id': user ? user.id : '',
        ...options.headers
    };
    
    try {
        const response = await fetch(API_BASE + url, { ...options, headers });
        
        if (response.status === 403) {
            throw new Error('Недостаточно прав');
        }
        
        if (response.status === 401) {
            localStorage.removeItem('userId');
            localStorage.removeItem('userRole');
            localStorage.removeItem('userName');
            window.location.href = '/static/login.html';
            return null;
        }
        
        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(errorText || response.statusText);
        }
        
        if (response.status === 204) return null;
        
        return await response.json();
        
    } catch (err) {
        console.error('API error:', err);
        throw err;
    }
}

function escapeHtml(str) {
    if (!str) return '';
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML;
}

function translateStatus(status) {
    const map = {
        new: 'Новый',
        in_progress: 'В работе',
        resolved: 'Решён',
        closed: 'Закрыт'
    };
    return map[status] || status;
}

function translatePriority(priority) {
    const map = {
        low: 'Низкий',
        medium: 'Средний',
        high: 'Высокий'
    };
    return map[priority] || priority;
}

function getStatusClass(status) {
    const map = {
        new: 'status-new',
        in_progress: 'status-in_progress',
        resolved: 'status-resolved',
        closed: 'status-closed'
    };
    return map[status] || '';
}

function getPriorityClass(priority) {
    const map = {
        low: 'priority-low',
        medium: 'priority-medium',
        high: 'priority-high'
    };
    return map[priority] || '';
}

function logout() {
    localStorage.removeItem('userId');
    localStorage.removeItem('userRole');
    localStorage.removeItem('userName');
    window.location.href = '/static/login.html';
}