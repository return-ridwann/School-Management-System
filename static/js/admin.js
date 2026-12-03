// last loaded lists used to pre fill the edit modals
let teachersCache = [];
let studentsCache = [];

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
    document.getElementById('createTeacherForm').addEventListener('submit', handleCreateTeacher);
    document.getElementById('createStudentForm').addEventListener('submit', handleCreateStudent);
    document.getElementById('studentClassFilter').addEventListener('change', loadStudents);
    document.getElementById('editTeacherForm').addEventListener('submit', saveTeacherEdit);
    document.getElementById('editStudentForm').addEventListener('submit', saveStudentEdit);

    await Promise.all([
        loadStats(),
        loadClasses(),
        loadTeachers(),
        loadSubjects(),
        loadStudents()
    ]);
});

// fill the summary cards at the top
async function loadStats() {
    try {
        const res = await fetch('/api/stats');
        const stats = await res.json();
        if (!res.ok) {
            showAlert(stats.error || 'Failed to load dashboard stats', 'danger');
            return;
        }

        document.getElementById('statStudents').textContent = stats.total_students;
        document.getElementById('statTeachers').textContent = stats.total_teachers;
        document.getElementById('statClasses').textContent = stats.total_classes;
        document.getElementById('statAttendance').textContent = stats.today_attendance_rate.toFixed(1) + '%';
    } catch (err) {
        console.error('Error loading stats:', err);
        showAlert('Network error while loading dashboard stats', 'danger');
    }
}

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
        const data = await res.json();
        if (!res.ok) {
            showAlert(data.error || 'Failed to load classes', 'danger');
            return;
        }
        const classes = data || [];

        const tbody = document.getElementById('classesTableBody');
        const subjectClassSelect = document.getElementById('subjectClassSelect');
        const filterClassSelect = document.getElementById('subjectFilterClassSelect');
        const studentClassSelect = document.getElementById('studentClassSelect');
        const studentClassFilter = document.getElementById('studentClassFilter');
        const previousSubjectFilter = filterClassSelect.value;
        const previousStudentFilter = studentClassFilter.value;

        if (classes.length === 0) {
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

        const classSelectOptions = '<option value="">Select class...</option>' +
            classes.map(c => `<option value="${c.id}">${escapeHtml(c.name)} (Room ${escapeHtml(c.room_number)})</option>`).join('');
        subjectClassSelect.innerHTML = classSelectOptions;
        studentClassSelect.innerHTML = classSelectOptions;
        document.getElementById('editStudentClass').innerHTML = classSelectOptions;

        const filterOptions = '<option value="">All Classes</option>' +
            classes.map(c => `<option value="${c.id}">${escapeHtml(c.name)}</option>`).join('');
        filterClassSelect.innerHTML = filterOptions;
        filterClassSelect.value = previousSubjectFilter;
        studentClassFilter.innerHTML = filterOptions;
        studentClassFilter.value = previousStudentFilter;
    } catch (err) {
        console.error('Error loading classes:', err);
        showAlert('Network error while loading classes', 'danger');
    }
}

async function loadTeachers() {
    try {
        const res = await fetch('/api/teachers');
        const teachers = await res.json();
        if (!res.ok) {
            showAlert(teachers.error || 'Failed to load teachers', 'danger');
            return;
        }

        teachersCache = teachers || [];
        const tbody = document.getElementById('teachersTableBody');
        if (teachersCache.length === 0) {
            tbody.innerHTML = '<tr><td colspan="4" class="text-center text-muted py-3">No teachers registered yet.</td></tr>';
        } else {
            tbody.innerHTML = teachersCache.map(t => `
                <tr>
                    <td>${t.id}</td>
                    <td>${escapeHtml(t.full_name)}</td>
                    <td>${escapeHtml(t.email)}</td>
                    <td>
                        <button class="btn btn-outline-primary btn-sm" onclick="openEditTeacher(${t.id})">Edit</button>
                        <button class="btn btn-danger btn-sm" onclick="deleteTeacher(${t.id})">Delete</button>
                    </td>
                </tr>
            `).join('');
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
        await Promise.all([loadClasses(), loadStats()]);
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
        await Promise.all([loadClasses(), loadSubjects(), loadStats()]);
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

async function handleCreateTeacher(e) {
    e.preventDefault();

    const nameInput = document.getElementById('teacherNameInput');
    const emailInput = document.getElementById('teacherEmailInput');
    const passwordInput = document.getElementById('teacherPasswordInput');

    const payload = {
        full_name: nameInput.value.trim(),
        email: emailInput.value.trim(),
        password: passwordInput.value
    };

    try {
        const res = await fetch('/api/teachers', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to register teacher', 'danger');
            return;
        }

        nameInput.value = '';
        emailInput.value = '';
        passwordInput.value = '';
        showAlert(`Teacher "${data.full_name}" registered successfully.`, 'success');
        await Promise.all([loadTeachers(), loadStats()]);
    } catch (err) {
        console.error('Error registering teacher:', err);
        showAlert('Network error while registering teacher', 'danger');
    }
}

async function loadStudents() {
    try {
        const classId = document.getElementById('studentClassFilter').value;
        const url = classId ? `/api/students?class_id=${encodeURIComponent(classId)}` : '/api/students';

        const res = await fetch(url);
        const students = await res.json();
        if (!res.ok) {
            showAlert(students.error || 'Failed to load students', 'danger');
            return;
        }

        studentsCache = students || [];
        const tbody = document.getElementById('studentsTableBody');
        if (studentsCache.length === 0) {
            tbody.innerHTML = '<tr><td colspan="6" class="text-center text-muted py-3">No students found.</td></tr>';
            return;
        }

        tbody.innerHTML = studentsCache.map(s => `
            <tr>
                <td>${s.roll_number}</td>
                <td>${escapeHtml(s.full_name)}</td>
                <td>${escapeHtml(s.email)}</td>
                <td>${escapeHtml(s.class_name)}</td>
                <td>${escapeHtml(s.guardian_phone || '-')}</td>
                <td>
                    <button class="btn btn-outline-primary btn-sm" onclick="openEditStudent(${s.id})">Edit</button>
                    <button class="btn btn-danger btn-sm" onclick="deleteStudent(${s.id})">Delete</button>
                </td>
            </tr>
        `).join('');
    } catch (err) {
        console.error('Error loading students:', err);
        showAlert('Network error while loading students', 'danger');
    }
}

async function handleCreateStudent(e) {
    e.preventDefault();

    const nameInput = document.getElementById('studentNameInput');
    const emailInput = document.getElementById('studentEmailInput');
    const passwordInput = document.getElementById('studentPasswordInput');
    const classSelect = document.getElementById('studentClassSelect');
    const rollInput = document.getElementById('studentRollInput');
    const phoneInput = document.getElementById('studentPhoneInput');

    const payload = {
        full_name: nameInput.value.trim(),
        email: emailInput.value.trim(),
        password: passwordInput.value,
        class_id: parseInt(classSelect.value, 10),
        roll_number: parseInt(rollInput.value, 10),
        guardian_phone: phoneInput.value.trim()
    };

    try {
        const res = await fetch('/api/students', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to register student', 'danger');
            return;
        }

        nameInput.value = '';
        emailInput.value = '';
        passwordInput.value = '';
        classSelect.value = '';
        rollInput.value = '';
        phoneInput.value = '';
        showAlert(`Student "${data.full_name}" registered successfully.`, 'success');
        await Promise.all([loadStudents(), loadStats()]);
    } catch (err) {
        console.error('Error registering student:', err);
        showAlert('Network error while registering student', 'danger');
    }
}

// show an error inside an open modal
function showModalAlert(boxId, message) {
    document.getElementById(boxId).innerHTML = `
        <div class="alert alert-danger py-2" role="alert">${escapeHtml(message)}</div>
    `;
}

function openEditTeacher(id) {
    const teacher = teachersCache.find(t => t.id === id);
    if (!teacher) {
        showAlert('Teacher not found, please refresh the page.', 'warning');
        return;
    }

    document.getElementById('editTeacherAlert').innerHTML = '';
    document.getElementById('editTeacherId').value = teacher.id;
    document.getElementById('editTeacherName').value = teacher.full_name;
    document.getElementById('editTeacherEmail').value = teacher.email;
    bootstrap.Modal.getOrCreateInstance(document.getElementById('editTeacherModal')).show();
}

async function saveTeacherEdit(e) {
    e.preventDefault();

    const id = document.getElementById('editTeacherId').value;
    const payload = {
        full_name: document.getElementById('editTeacherName').value.trim(),
        email: document.getElementById('editTeacherEmail').value.trim()
    };

    try {
        const res = await fetch('/api/teachers/' + id, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (!res.ok) {
            showModalAlert('editTeacherAlert', data.error || 'Failed to update teacher');
            return;
        }

        bootstrap.Modal.getOrCreateInstance(document.getElementById('editTeacherModal')).hide();
        showAlert(`Teacher "${data.full_name}" updated successfully.`, 'success');
        // subjects table shows teacher names too
        await Promise.all([loadTeachers(), loadSubjects()]);
    } catch (err) {
        console.error('Error updating teacher:', err);
        showModalAlert('editTeacherAlert', 'Network error while updating teacher');
    }
}

async function deleteTeacher(id) {
    const teacher = teachersCache.find(t => t.id === id);
    const name = teacher ? teacher.full_name : 'this teacher';
    if (!confirm(`Delete ${name}? Their notices will be deleted too. This cannot be undone.`)) {
        return;
    }

    try {
        const res = await fetch('/api/teachers/' + id, { method: 'DELETE' });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to delete teacher', 'danger');
            return;
        }

        showAlert('Teacher deleted successfully.', 'success');
        await Promise.all([loadTeachers(), loadSubjects(), loadStats()]);
    } catch (err) {
        console.error('Error deleting teacher:', err);
        showAlert('Network error while deleting teacher', 'danger');
    }
}

function openEditStudent(id) {
    const student = studentsCache.find(s => s.id === id);
    if (!student) {
        showAlert('Student not found, please refresh the page.', 'warning');
        return;
    }

    document.getElementById('editStudentAlert').innerHTML = '';
    document.getElementById('editStudentId').value = student.id;
    document.getElementById('editStudentName').value = student.full_name;
    document.getElementById('editStudentEmail').value = student.email;
    document.getElementById('editStudentClass').value = student.class_id;
    document.getElementById('editStudentRoll').value = student.roll_number;
    document.getElementById('editStudentPhone').value = student.guardian_phone || '';
    bootstrap.Modal.getOrCreateInstance(document.getElementById('editStudentModal')).show();
}

async function saveStudentEdit(e) {
    e.preventDefault();

    const id = document.getElementById('editStudentId').value;
    const payload = {
        full_name: document.getElementById('editStudentName').value.trim(),
        email: document.getElementById('editStudentEmail').value.trim(),
        class_id: parseInt(document.getElementById('editStudentClass').value, 10),
        roll_number: parseInt(document.getElementById('editStudentRoll').value, 10),
        guardian_phone: document.getElementById('editStudentPhone').value.trim()
    };

    try {
        const res = await fetch('/api/students/' + id, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (!res.ok) {
            showModalAlert('editStudentAlert', data.error || 'Failed to update student');
            return;
        }

        bootstrap.Modal.getOrCreateInstance(document.getElementById('editStudentModal')).hide();
        showAlert(`Student "${data.full_name}" updated successfully.`, 'success');
        await loadStudents();
    } catch (err) {
        console.error('Error updating student:', err);
        showModalAlert('editStudentAlert', 'Network error while updating student');
    }
}

async function deleteStudent(id) {
    const student = studentsCache.find(s => s.id === id);
    const name = student ? student.full_name : 'this student';
    if (!confirm(`Delete ${name}? Their attendance and marks will be deleted too. This cannot be undone.`)) {
        return;
    }

    try {
        const res = await fetch('/api/students/' + id, { method: 'DELETE' });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to delete student', 'danger');
            return;
        }

        showAlert('Student deleted successfully.', 'success');
        await Promise.all([loadStudents(), loadStats()]);
    } catch (err) {
        console.error('Error deleting student:', err);
        showAlert('Network error while deleting student', 'danger');
    }
}
