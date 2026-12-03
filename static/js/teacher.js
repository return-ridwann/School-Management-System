let subjectsCache = [];
let currentAttendanceRoster = [];

document.addEventListener('DOMContentLoaded', async () => {
    const user = await checkAuth('teacher');
    if (!user) {
        return;
    }

    const badge = document.getElementById('userNameDisplay');
    if (badge) {
        badge.textContent = `${user.full_name} (${user.role})`;
    }

    const dateInput = document.getElementById('attDateInput');
    if (dateInput) {
        const now = new Date();
        const yyyy = now.getFullYear();
        const mm = String(now.getMonth() + 1).padStart(2, '0');
        const dd = String(now.getDate()).padStart(2, '0');
        dateInput.value = `${yyyy}-${mm}-${dd}`;
    }

    document.getElementById('loadRosterBtn').addEventListener('click', loadAttendanceRoster);
    document.getElementById('saveAttendanceBtn').addEventListener('click', saveAttendance);
    document.getElementById('loadMarksBtn').addEventListener('click', loadMarksSheet);

    await Promise.all([
        loadClassesDropdown(),
        loadSubjectsDropdown()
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

async function loadClassesDropdown() {
    try {
        const res = await fetch('/api/classes');
        const classes = await res.json();
        if (!res.ok) {
            showAlert(classes.error || 'Failed to load classes', 'danger');
            return;
        }

        const select = document.getElementById('attClassSelect');
        if (!classes || classes.length === 0) {
            select.innerHTML = '<option value="">No classes available</option>';
            return;
        }
        select.innerHTML = '<option value="">Select class...</option>' +
            classes.map(c => `<option value="${c.id}">${escapeHtml(c.name)} (Room ${escapeHtml(c.room_number)})</option>`).join('');
    } catch (err) {
        console.error('Error loading classes:', err);
        showAlert('Network error while loading classes', 'danger');
    }
}

async function loadSubjectsDropdown() {
    try {
        const res = await fetch('/api/subjects');
        const subjects = await res.json();
        if (!res.ok) {
            showAlert(subjects.error || 'Failed to load subjects', 'danger');
            return;
        }

        subjectsCache = subjects || [];
        const select = document.getElementById('marksSubjectSelect');
        if (subjectsCache.length === 0) {
            select.innerHTML = '<option value="">No subjects available</option>';
            return;
        }
        select.innerHTML = '<option value="">Select subject...</option>' +
            subjectsCache.map(s => `<option value="${s.id}">${escapeHtml(s.name)} (${escapeHtml(s.code)}) - ${escapeHtml(s.class_name)}</option>`).join('');
    } catch (err) {
        console.error('Error loading subjects:', err);
        showAlert('Network error while loading subjects', 'danger');
    }
}

async function loadAttendanceRoster() {
    const classId = document.getElementById('attClassSelect').value;
    const date = document.getElementById('attDateInput').value;
    const saveBtn = document.getElementById('saveAttendanceBtn');

    if (!classId || !date) {
        showAlert('Please select both a class and a date.', 'warning');
        return;
    }

    try {
        const res = await fetch(`/api/attendance?class_id=${encodeURIComponent(classId)}&date=${encodeURIComponent(date)}`);
        const records = await res.json();
        if (!res.ok) {
            showAlert(records.error || 'Failed to load attendance roster', 'danger');
            return;
        }

        currentAttendanceRoster = records || [];
        const tbody = document.getElementById('attendanceTableBody');

        if (currentAttendanceRoster.length === 0) {
            tbody.innerHTML = '<tr><td colspan="3" class="text-center text-muted py-3">No students enrolled in this class.</td></tr>';
            saveBtn.classList.add('d-none');
            return;
        }

        tbody.innerHTML = currentAttendanceRoster.map(r => {
            const status = r.status || 'present';
            return `
                <tr>
                    <td>${r.roll_number}</td>
                    <td>${escapeHtml(r.full_name)}</td>
                    <td>
                        <div class="d-flex gap-3">
                            <div class="form-check form-check-inline">
                                <input class="form-check-input" type="radio" name="att_${r.student_id}" id="att_present_${r.student_id}" value="present" ${status === 'present' ? 'checked' : ''}>
                                <label class="form-check-label" for="att_present_${r.student_id}">Present</label>
                            </div>
                            <div class="form-check form-check-inline">
                                <input class="form-check-input" type="radio" name="att_${r.student_id}" id="att_absent_${r.student_id}" value="absent" ${status === 'absent' ? 'checked' : ''}>
                                <label class="form-check-label" for="att_absent_${r.student_id}">Absent</label>
                            </div>
                            <div class="form-check form-check-inline">
                                <input class="form-check-input" type="radio" name="att_${r.student_id}" id="att_late_${r.student_id}" value="late" ${status === 'late' ? 'checked' : ''}>
                                <label class="form-check-label" for="att_late_${r.student_id}">Late</label>
                            </div>
                        </div>
                    </td>
                </tr>
            `;
        }).join('');

        saveBtn.classList.remove('d-none');
    } catch (err) {
        console.error('Error loading attendance roster:', err);
        showAlert('Network error while loading attendance roster', 'danger');
    }
}

async function saveAttendance() {
    const date = document.getElementById('attDateInput').value;
    if (!date || currentAttendanceRoster.length === 0) {
        return;
    }

    const records = currentAttendanceRoster.map(r => {
        const checked = document.querySelector(`input[name="att_${r.student_id}"]:checked`);
        return {
            student_id: r.student_id,
            status: checked ? checked.value : 'present'
        };
    });

    try {
        const res = await fetch('/api/attendance', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ date, records })
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to save attendance', 'danger');
            return;
        }

        showAlert(`Attendance saved for ${date}.`, 'success');
    } catch (err) {
        console.error('Error saving attendance:', err);
        showAlert('Network error while saving attendance', 'danger');
    }
}

async function loadMarksSheet() {
    const subjectId = document.getElementById('marksSubjectSelect').value;
    const examType = document.getElementById('marksExamTypeSelect').value;

    if (!subjectId) {
        showAlert('Please select a subject.', 'warning');
        return;
    }

    const subject = subjectsCache.find(s => String(s.id) === String(subjectId));
    if (!subject) {
        showAlert('Selected subject not found.', 'danger');
        return;
    }

    try {
        const [studentsRes, marksRes] = await Promise.all([
            fetch(`/api/students?class_id=${encodeURIComponent(subject.class_id)}`),
            fetch(`/api/marks?subject_id=${encodeURIComponent(subjectId)}&exam_type=${encodeURIComponent(examType)}`)
        ]);

        const students = await studentsRes.json();
        const marks = await marksRes.json();

        if (!studentsRes.ok) {
            showAlert(students.error || 'Failed to load students', 'danger');
            return;
        }
        if (!marksRes.ok) {
            showAlert(marks.error || 'Failed to load marks', 'danger');
            return;
        }

        const markByStudent = {};
        (marks || []).forEach(m => {
            markByStudent[m.student_id] = m;
        });

        const tbody = document.getElementById('marksTableBody');
        if (!students || students.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" class="text-center text-muted py-3">No students enrolled in this class.</td></tr>';
            return;
        }

        tbody.innerHTML = students.map(st => {
            const existing = markByStudent[st.id];
            const scoreVal = existing ? existing.score : '';
            const gradeVal = existing ? existing.letter_grade : '-';

            return `
                <tr>
                    <td>${st.roll_number}</td>
                    <td>${escapeHtml(st.full_name)}</td>
                    <td>
                        <input type="number" class="form-control form-control-sm" id="score_${st.id}" min="0" max="100" step="0.5" value="${scoreVal}" placeholder="0 - 100">
                    </td>
                    <td>
                        <span id="grade_${st.id}" class="badge bg-secondary">${escapeHtml(gradeVal)}</span>
                    </td>
                    <td>
                        <button type="button" class="btn btn-primary btn-sm" onclick="saveMark(${st.id})">Save</button>
                    </td>
                </tr>
            `;
        }).join('');
    } catch (err) {
        console.error('Error loading marks sheet:', err);
        showAlert('Network error while loading marks sheet', 'danger');
    }
}

async function saveMark(studentId) {
    const subjectId = parseInt(document.getElementById('marksSubjectSelect').value, 10);
    const examType = document.getElementById('marksExamTypeSelect').value;
    const scoreInput = document.getElementById(`score_${studentId}`);
    const score = parseFloat(scoreInput.value);

    if (isNaN(score) || score < 0 || score > 100) {
        showAlert('Please enter a valid score between 0 and 100.', 'warning');
        return;
    }

    try {
        const res = await fetch('/api/marks', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                student_id: studentId,
                subject_id: subjectId,
                exam_type: examType,
                score: score
            })
        });
        const data = await res.json();

        if (!res.ok) {
            showAlert(data.error || 'Failed to save mark', 'danger');
            return;
        }

        const gradeBadge = document.getElementById(`grade_${studentId}`);
        if (gradeBadge) {
            gradeBadge.textContent = data.letter_grade || '-';
        }
        showAlert('Mark saved successfully.', 'success');
    } catch (err) {
        console.error('Error saving mark:', err);
        showAlert('Network error while saving mark', 'danger');
    }
}

