let incidentId = null;
let currentUser = null;

document.addEventListener('DOMContentLoaded', async () => {
    currentUser = getCurrentUser();
    if (!currentUser) return;
    
    const urlParams = new URLSearchParams(window.location.search);
    incidentId = urlParams.get('id');
    
    if (!incidentId) {
        alert('Не указан ID инцидента');
        window.location.href = '/static/incidents.html';
        return;
    }

    await loadIncident();
    await loadComments();

    document.getElementById('add-comment-form').addEventListener('submit', addComment);
    document.getElementById('logout-btn').addEventListener('click', () => {
        localStorage.removeItem('userId');
        localStorage.removeItem('userRole');
        localStorage.removeItem('userName');
        window.location.href = '/static/login.html';
    });
});

async function loadIncident() {
    const container = document.getElementById('incident-details');
    try {
        const incident = await apiRequest('/incidents/' + incidentId);
        renderIncident(incident);
    } catch (err) {
        container.innerHTML = '<div class="error">Ошибка загрузки: ' + err.message + '</div>';
    }
}

function renderIncident(incident) {
    const container = document.getElementById('incident-details');
    document.getElementById('incident-id').textContent = incident.id;
    
    const canEdit = (incident.status === 'new') && 
        (currentUser.role === 'admin' || currentUser.id === incident.created_by);

    const canChangeStatus = currentUser.role === 'operator' || currentUser.role === 'admin';
    const canAssign = currentUser.role === 'operator' || currentUser.role === 'admin';

    container.innerHTML = 
        '<div class="card">' +
            '<div class="field"><label>Название:</label> <span id="incident-title">' + escapeHtml(incident.title) + '</span></div>' +
            '<div class="field"><label>Описание:</label> <div id="incident-desc">' + escapeHtml(incident.description) + '</div></div>' +
            '<div class="field"><label>Статус:</label> ' +
                '<span id="incident-status">' + translateStatus(incident.status) + '</span>' +
                (canChangeStatus ? '<button id="change-status-btn" class="small">Сменить статус</button>' : '') +
            '</div>' +
            '<div class="field"><label>Приоритет:</label> ' + translatePriority(incident.priority) + '</div>' +
            '<div class="field"><label>Ответственный:</label> ' +
                '<span id="incident-assignee">' + (incident.assignee_name || 'Не назначен') + '</span>' +
                (canAssign ? '<button id="assign-btn" class="small">Назначить</button>' : '') +
            '</div>' +
            '<div class="field"><label>Создал:</label> ' + (incident.creator_name || '—') + '</div>' +
            '<div class="field"><label>Дата создания:</label> ' + new Date(incident.created_at).toLocaleString('ru-RU') + '</div>' +
            '<div class="field"><label>Последнее обновление:</label> ' + new Date(incident.updated_at).toLocaleString('ru-RU') + '</div>' +
        '</div>';

    if (canChangeStatus) {
        document.getElementById('change-status-btn').addEventListener('click', function() {
            showStatusModal(incident);
        });
    }
    
    if (canAssign) {
        document.getElementById('assign-btn').addEventListener('click', function() {
            showAssignModal();
        });
    }
}

async function loadComments() {
    const container = document.getElementById('comments-list');
    try {
        const comments = await apiRequest('/incidents/' + incidentId + '/comments');
        
        if (!comments || comments.length === 0) {
            container.innerHTML = '<p>Нет комментариев</p>';
            return;
        }
        
        let html = '';
        comments.forEach(function(c) {
            const canDelete = (c.user_id === currentUser.id || currentUser.role === 'admin');
            html += '<div class="comment" data-id="' + c.id + '">' +
                '<div class="comment-header">' +
                    '<strong>' + (c.user_name || 'Пользователь') + '</strong>' +
                    '<span>' + new Date(c.created_at).toLocaleString('ru-RU') + '</span>' +
                    (canDelete ? '<button class="delete-comment" data-id="' + c.id + '">×</button>' : '') +
                '</div>' +
                '<div class="comment-text">' + escapeHtml(c.text) + '</div>' +
            '</div>';
        });
        
        container.innerHTML = html;
        
        // Добавляем обработчики для кнопок удаления
        document.querySelectorAll('.delete-comment').forEach(function(btn) {
            btn.addEventListener('click', async function(e) {
                e.stopPropagation();
                const commentId = btn.getAttribute('data-id');
                if (confirm('Удалить комментарий?')) {
                    try {
                        await apiRequest('/incident-comments/' + commentId, { method: 'DELETE' });
                        loadComments();
                    } catch (err) {
                        alert('Ошибка удаления: ' + err.message);
                    }
                }
            });
        });
        
    } catch (err) {
        container.innerHTML = '<div class="error">Ошибка загрузки комментариев: ' + err.message + '</div>';
    }
}

async function addComment(e) {
    e.preventDefault();
    const text = document.getElementById('comment-text').value.trim();
    if (!text) return;
    
    try {
        await apiRequest('/incidents/' + incidentId + '/comments', {
            method: 'POST',
            body: JSON.stringify({ text: text })
        });
        document.getElementById('comment-text').value = '';
        loadComments();
    } catch (err) {
        alert('Ошибка добавления комментария: ' + err.message);
    }
}

function showStatusModal(incident) {
    const statusNames = {
        'new': 'Новый',
        'in_progress': 'В работе',
        'resolved': 'Решён',
        'closed': 'Закрыт'
    };
    
    const validTransitions = {
        'new': ['in_progress'],
        'in_progress': ['new', 'resolved'],
        'resolved': ['in_progress', 'closed'],
        'closed': ['resolved']
    };
    
    const currentStatus = incident.status;
    const allowedStatuses = validTransitions[currentStatus] || [];
    
    if (allowedStatuses.length === 0) {
        alert('Нет доступных переходов для этого статуса');
        return;
    }
    
    let options = 'Доступные статусы:\n\n';
    allowedStatuses.forEach(function(status) {
        options += status + ' - ' + statusNames[status] + '\n';
    });
    options += '\nТекущий статус: ' + currentStatus + ' (' + statusNames[currentStatus] + ')';
    options += '\n\nВведите новый статус:';
    
    const newStatus = prompt(options);
    if (!newStatus) return;
    
    const trimmedStatus = newStatus.trim();
    
    if (!allowedStatuses.includes(trimmedStatus)) {
        alert('Недопустимый переход статуса!\nДоступны только: ' + allowedStatuses.join(', '));
        return;
    }
    
    updateIncident({ status: trimmedStatus });
}

async function showAssignModal() {
    try {
        const users = await apiRequest('/users');
        let userList = 'Доступные пользователи:\n\n';
        users.forEach(function(u) {
            userList += u.id + ': ' + u.name + ' (' + u.role + ')\n';
        });
        userList += '\nВведите ID ответственного:';
        
        const userId = prompt(userList);
        if (userId && !isNaN(userId)) {
            await apiRequest('/incidents/' + incidentId + '/assign', {
                method: 'POST',
                body: JSON.stringify({ assignee_id: parseInt(userId) })
            });
            loadIncident();
        }
    } catch (err) {
        alert('Ошибка назначения: ' + err.message);
    }
}

async function updateIncident(data) {
    try {
        await apiRequest('/incidents/' + incidentId, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
        loadIncident();
        alert('Инцидент обновлён!');
    } catch (err) {
        alert('Ошибка обновления: ' + err.message);
    }
}