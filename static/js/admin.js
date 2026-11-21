document.addEventListener('DOMContentLoaded', async () => {
    const user = await checkAuth('admin');
    if (!user) {
        return;
    }

    const badge = document.getElementById('userNameDisplay');
    if (badge) {
        badge.textContent = `${user.full_name} (${user.role})`;
    }

    document.getElementById('createClassForm').addEventListener('submit', handleCreateClass);
    document.getElementById('createSubjectForm').addEventListener('submit', handleCreateSubject);
    document.getElementById('subjectFilterClassSelect').addEventListener('change', loadSubjects);

    await Promise.all([
        loadClasses(),
        loadTeachersDropdown(),
        loadSubjects()
    ]);
});

function showAlert(message, type = 'success') {
    const alertBox = document.getElementById('alertBox');
    alertBox.innerHTML = `
        <div class="alert alert-${type} alert-dismissible fade show" role="alert">
            ${escapeHtml(message)}
            <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
        </div>
    `;
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = String(text ?? '');
    return div.innerHTML;
}

async function loadClasses() {
    try {
        const res = await fetch('/api/classes');
        const classes = await res.json();
        if (!res.ok) {
            showAlert(classes.error || 'Failed to load classes', 'danger');
            return;
        }

        const tbody = document.getElementById('classesTableBody');
        const subjectClassSelect = document.getElementById('subjectClassSelect');
        const filterClassSelect = document.getElementById('subjectFilterClassSelect');
        const previousFilter = filterClassSelect.value;

        if (!classes || classes.length === 0) {
            tbody.innerHTML = '<tr><td colspan="4" class="text-center text-muted py-3">No classes found.</td></tr>';
        } else {
            tbody.innerHTML = classes.map(c => `
                <tr>
                    <td>${c.id}</td>
                    <td>${escapeHtml(c.name)}</td>
                    <td>${escapeHtml(c.room_number)}</td>
                    <td>
                        <button class="btn btn-danger btn-sm" onclick="deleteClass(${c.id})">Delete</button>
                    </td>
                </tr>
            `).join('');
        }

        subjectClassSelect.innerHTML = '<option value="">Select class...</option>' +
            classes.map(c => `<option value="${c.id}">${escapeHtml(c.name)} (Room ${escapeHtml(c.room_number)})</option>`).join('');

        filterClassSelect.innerHTML = '<option value="">All Classes</option>' +
            classes.map(c => `<option value="${c.id}">${escapeHtml(c.name)}</option>`).join('');
        filterClassSelect.value = previousFilter;
    } catch (err) {
        console.error('Error loading classes:', err);
        showAlert('Network error while loading classes', 'danger');
    }
}

async function loadTeachersDropdown() {
    try {
        const res = await fetch('/api/teachers');
        const teachers = await res.json();
        if (!res.ok) {
            showAlert(teachers.error || 'Failed to load teachers', 'danger');
            return;
        }

        const select = document.getElementById('subjectTeacherSelect');
        if (!teachers || teachers.length === 0) {
            select.innerHTML = '<option value="">No teachers available</option>';
            return;
        }

        select.innerHTML = '<option value="">Select teacher...</option>' +
            teachers.map(t => `<option value="${t.id}">${escapeHtml(t.full_name)} (${escapeHtml(t.email)})</option>`).join('');
    } catch (err) {
        console.error('Error loading teachers:', err);
        showAlert('Network error while loading teachers', 'danger');
    }
}

async function loadSubjects() {
    try {
        const classId = document.getElementById('subjectFilterClassSelect').value;
        const url = classId ? `/api/subjects?class_id=${encodeURIComponent(classId)}` : '/api/subjects';

        const res = await fetch(url);
        const subjects = await res.json();
        if (!res.ok) {
            showAlert(subjects.error || 'Failed to load subjects', 'danger');
            return;
        }

        const tbody = document.getElementById('subjectsTableBody');
        if (!subjects || subjects.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" class="text-center text-muted py-3">No subjects found.</td></tr>';
            return;
        }

        tbody.innerHTML = subjects.map(s => `
            <tr>
                <td>${escapeHtml(s.name)}</td>
                <td>${escapeHtml(s.code)}</td>
                <td>${escapeHtml(s.class_name)}</td>
                <td>${escapeHtml(s.teacher_name)}</td>
                <td>
                    <button class="btn btn-danger btn-sm" onclick="deleteSubject(${s.id})">Delete</button>
                </td>
            </tr>
        `).join('');
    } catch (err) {
        console.error('Error loading subjects:', err);
        showAlert('Network error while loading subjects', 'danger');
    }
}

async function handleCreateClass(e) {
    e.preventDefault();

    const nameInput = document.getElementById('classNameInput');
    const roomInput = document.getElementById('roomNumberInput');
    const name = nameInput.value.trim();
    const room_number = roomInput.value.trim();

    try {
        const res = await fetch('/api/classes', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, room_number })
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to create class', 'danger');
            return;
        }

        nameInput.value = '';
        roomInput.value = '';
        showAlert(`Class "${data.name}" created successfully.`, 'success');
        await loadClasses();
    } catch (err) {
        console.error('Error creating class:', err);
        showAlert('Network error while creating class', 'danger');
    }
}

async function handleCreateSubject(e) {
    e.preventDefault();

    const nameInput = document.getElementById('subjectNameInput');
    const codeInput = document.getElementById('subjectCodeInput');
    const classSelect = document.getElementById('subjectClassSelect');
    const teacherSelect = document.getElementById('subjectTeacherSelect');

    const payload = {
        name: nameInput.value.trim(),
        code: codeInput.value.trim(),
        class_id: Number(classSelect.value),
        teacher_id: Number(teacherSelect.value)
    };

    try {
        const res = await fetch('/api/subjects', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to create subject', 'danger');
            return;
        }

        nameInput.value = '';
        codeInput.value = '';
        classSelect.value = '';
        teacherSelect.value = '';
        showAlert(`Subject "${data.name}" created successfully.`, 'success');
        await loadSubjects();
    } catch (err) {
        console.error('Error creating subject:', err);
        showAlert('Network error while creating subject', 'danger');
    }
}

async function deleteClass(id) {
    try {
        const res = await fetch('/api/classes/' + id, { method: 'DELETE' });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to delete class', 'danger');
            return;
        }

        showAlert('Class deleted successfully.', 'success');
        await Promise.all([loadClasses(), loadSubjects()]);
    } catch (err) {
        console.error('Error deleting class:', err);
        showAlert('Network error while deleting class', 'danger');
    }
}

async function deleteSubject(id) {
    try {
        const res = await fetch('/api/subjects/' + id, { method: 'DELETE' });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to delete subject', 'danger');
            return;
        }

        showAlert('Subject deleted successfully.', 'success');
        await loadSubjects();
    } catch (err) {
        console.error('Error deleting subject:', err);
        showAlert('Network error while deleting subject', 'danger');
    }
}

