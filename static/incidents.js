let currentFilters = {
    status: '',
    priority: '',
    assignee_id: '',
    title: '',
    limit: 10,
    offset: 0
};
let totalCount = 0;

document.addEventListener('DOMContentLoaded', async () => {
    const user = getCurrentUser();
    if (!user) return;

    document.getElementById('userInfo').textContent = user.name + ' (' + getRoleName(user.role) + ')';

    try {
        const users = await apiRequest('/users');
        const assigneeSelect = document.getElementById('filter-assignee');
        let options = '<option value="">Любой</option>';
        users.forEach(function(u) {
            options += '<option value="' + u.id + '">' + u.name + '</option>';
        });
        assigneeSelect.innerHTML = options;
    } catch (err) {
        console.error('Не удалось загрузить пользователей', err);
    }

    loadIncidents();

    document.getElementById('apply-filters').addEventListener('click', function() {
        currentFilters.status = document.getElementById('filter-status').value;
        currentFilters.priority = document.getElementById('filter-priority').value;
        currentFilters.assignee_id = document.getElementById('filter-assignee').value;
        currentFilters.title = document.getElementById('search-title').value;
        currentFilters.offset = 0;
        loadIncidents();
    });

    document.getElementById('reset-filters').addEventListener('click', function() {
        document.getElementById('filter-status').value = '';
        document.getElementById('filter-priority').value = '';
        document.getElementById('filter-assignee').value = '';
        document.getElementById('search-title').value = '';
        currentFilters = {
            status: '',
            priority: '',
            assignee_id: '',
            title: '',
            limit: 10,
            offset: 0
        };
        loadIncidents();
    });

    document.getElementById('prev-page').addEventListener('click', function() {
        if (currentFilters.offset >= currentFilters.limit) {
            currentFilters.offset -= currentFilters.limit;
            loadIncidents();
        }
    });

    document.getElementById('next-page').addEventListener('click', function() {
        if (currentFilters.offset + currentFilters.limit < totalCount) {
            currentFilters.offset += currentFilters.limit;
            loadIncidents();
        }
    });
});

async function loadIncidents() {
    const container = document.getElementById('incidents-list');
    const loading = document.getElementById('loading');
    const empty = document.getElementById('empty');
    const pagination = document.getElementById('pagination');

    loading.style.display = 'block';
    empty.style.display = 'none';
    container.innerHTML = '';
    pagination.style.display = 'none';

    const params = new URLSearchParams();
    if (currentFilters.status) params.append('status', currentFilters.status);
    if (currentFilters.priority) params.append('priority', currentFilters.priority);
    if (currentFilters.assignee_id) params.append('assignee_id', currentFilters.assignee_id);
    if (currentFilters.title) params.append('title', currentFilters.title);
    params.append('limit', currentFilters.limit);
    params.append('offset', currentFilters.offset);

    try {
        const data = await apiRequest('/incidents?' + params.toString());
        const incidents = data.incidents || [];
        totalCount = data.total || incidents.length;

        loading.style.display = 'none';

        if (incidents.length === 0) {
            empty.style.display = 'block';
            return;
        }

        pagination.style.display = 'flex';
        renderIncidents(incidents);
        updatePagination();
    } catch (err) {
        loading.style.display = 'none';
        container.innerHTML = '<div class="error">Ошибка: ' + err.message + '</div>';
    }
}

function renderIncidents(incidents) {
    const container = document.getElementById('incidents-list');
    
    let html = '<table class="incidents-table"><thead><tr>';
    html += '<th>ID</th><th>Название</th><th>Статус</th><th>Приоритет</th>';
    html += '<th>Ответственный</th><th>Дата</th><th>Действия</th></tr></thead><tbody>';
    
    incidents.forEach(function(inc) {
        html += '<tr>';
        html += '<td>#' + inc.id + '</td>';
        html += '<td><a href="/static/incident.html?id=' + inc.id + '">' + escapeHtml(inc.title) + '</a></td>';
        html += '<td><span class="status-badge ' + getStatusClass(inc.status) + '">' + translateStatus(inc.status) + '</span></td>';
        html += '<td class="' + getPriorityClass(inc.priority) + '">' + translatePriority(inc.priority) + '</td>';
        html += '<td>' + (inc.assignee_name || 'Не назначен') + '</td>';
        html += '<td>' + new Date(inc.created_at).toLocaleDateString('ru-RU') + '</td>';
        html += '<td><a href="/static/incident.html?id=' + inc.id + '">Просмотр</a></td>';
        html += '</tr>';
    });
    
    html += '</tbody></table>';
    container.innerHTML = html;
}

function updatePagination() {
    const pageNum = Math.floor(currentFilters.offset / currentFilters.limit) + 1;
    document.getElementById('page-info').textContent = 'Страница ' + pageNum;
    document.getElementById('prev-page').disabled = currentFilters.offset === 0;
    document.getElementById('next-page').disabled = currentFilters.offset + currentFilters.limit >= totalCount;
}

function getRoleName(role) {
    const roles = {
        'admin': 'Админ',
        'operator': 'Оператор',
        'employee': 'Сотрудник'
    };
    return roles[role] || role;
}