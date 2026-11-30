// notice board helpers shared by admin, teacher and student

function noticeEscape(text) {
    const div = document.createElement('div');
    div.textContent = String(text ?? '');
    return div.innerHTML;
}

function showNoticeMessage(message, type) {
    const box = document.getElementById('noticeAlert');
    if (!box) {
        return;
    }
    box.innerHTML = `
        <div class="alert alert-${type} alert-dismissible py-2 mb-3" role="alert">
            ${noticeEscape(message)}
            <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
        </div>
    `;
}


function formatNoticeDate(value) {
    if (!value) {
        return '';
    }
    const d = new Date(value.replace(' ', 'T') + (value.includes('Z') ? '' : 'Z'));
    if (isNaN(d.getTime())) {
        return value;
    }
    return d.toLocaleString();
}

// load notices into #noticeList (admin/teacher) or #noticesList (student)
async function loadNotices(canDelete) {
    const list = document.getElementById('noticeList') || document.getElementById('noticesList');
    if (!list) {
        return;
    }

    try {
        const res = await fetch('/api/notices');
        const data = await res.json();
        if (!res.ok) {
            list.innerHTML = `<div class="list-group-item text-danger">${noticeEscape(data.error || 'Failed to load notices')}</div>`;
            return;
        }

        if (data.length === 0) {
            list.innerHTML = '<div class="list-group-item text-center text-muted py-3">No notices yet.</div>';
            return;
        }

        list.innerHTML = data.map(n => {
            let deleteBtn = '';
            if (canDelete) {
                deleteBtn = `<button type="button" class="btn btn-outline-danger btn-sm" onclick="deleteNotice(${n.id})">Delete</button>`;
            }
            return `
                <div class="list-group-item py-3">
                    <div class="d-flex justify-content-between align-items-start gap-3">
                        <div>
                            <h3 class="h6 fw-bold mb-1">${noticeEscape(n.title)}</h3>
                            <p class="mb-2" style="white-space: pre-line;">${noticeEscape(n.content)}</p>
                            <small class="text-muted">Posted by ${noticeEscape(n.author_name)} on ${noticeEscape(formatNoticeDate(n.created_at))}</small>
                        </div>
                        ${deleteBtn}
                    </div>
                </div>
            `;
        }).join('');
    } catch (err) {
        console.error('Load notices error:', err);
        list.innerHTML = '<div class="list-group-item text-danger">Failed to load notices.</div>';
    }
}

// post a notice from given inputs then reload the list
async function postNotice(titleInputId, contentInputId, canDelete) {
    const titleInput = document.getElementById(titleInputId);
    const contentInput = document.getElementById(contentInputId);
    const title = titleInput.value.trim();
    const content = contentInput.value.trim();

    if (title === '' || content === '') {
        showNoticeMessage('Title and content are required.', 'warning');
        return;
    }

    try {
        const res = await fetch('/api/notices', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ title: title, content: content })
        });
        const data = await res.json();
        if (!res.ok) {
            showNoticeMessage(data.error || 'Failed to post notice', 'danger');
            return;
        }

        titleInput.value = '';
        contentInput.value = '';
        showNoticeMessage('Notice posted.', 'success');
        await loadNotices(canDelete);
    } catch (err) {
        console.error('Post notice error:', err);
        showNoticeMessage('Failed to post notice.', 'danger');
    }
}

// admin only
async function deleteNotice(id) {
    if (!confirm('Delete this notice?')) {
        return;
    }

    try {
        const res = await fetch(`/api/notices/${id}`, { method: 'DELETE' });
        const data = await res.json();
        if (!res.ok) {
            showNoticeMessage(data.error || 'Failed to delete notice', 'danger');
            return;
        }
        showNoticeMessage('Notice deleted.', 'success');
        await loadNotices(true);
    } catch (err) {
        console.error('Delete notice error:', err);
        showNoticeMessage('Failed to delete notice.', 'danger');
    }
}

// wire up a post form if the page has one
function setupNoticeForm(formId, titleInputId, contentInputId, canDelete) {
    const form = document.getElementById(formId);
    if (!form) {
        return;
    }
    form.addEventListener('submit', (e) => {
        e.preventDefault();
        postNotice(titleInputId, contentInputId, canDelete);
    });
}
