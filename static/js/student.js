document.addEventListener('DOMContentLoaded', async () => {
    const user = await checkAuth('student');
    if (!user) {
        return;
    }

    const badge = document.getElementById('userNameDisplay');
    if (badge) {
        badge.textContent = `${user.full_name} (${user.role})`;
    }

    await Promise.all([
        loadProfile(),
        loadAttendance(),
        loadMarks(),
        loadNotices(false)
    ]);
});

// add an alert, keep earlier ones so several failures all show
function showAlert(message, type = 'danger') {
    const alertBox = document.getElementById('alertBox');
    alertBox.insertAdjacentHTML('beforeend', `
        <div class="alert alert-${type} alert-dismissible fade show" role="alert">
            ${escapeHtml(message)}
            <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
        </div>
    `);
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = String(text ?? '');
    return div.innerHTML;
}

// fetch json and throw a readable error if the request fails
async function fetchJSON(url) {
    const res = await fetch(url);
    let data = null;
    try {
        data = await res.json();
    } catch (err) {
        data = null;
    }
    if (!res.ok) {
        throw new Error((data && data.error) || `Request failed (${res.status})`);
    }
    return data;
}

// same scale as CalculateLetterGrade in db/academic_queries.go
function letterGrade(score) {
    if (score >= 80) return 'A+';
    if (score >= 70) return 'A';
    if (score >= 60) return 'A-';
    if (score >= 50) return 'B';
    if (score >= 40) return 'C';
    return 'F';
}

async function loadProfile() {
    const card = document.getElementById('profileCard');
    try {
        const p = await fetchJSON('/api/my-profile');
        card.innerHTML = `
            <h3 class="h5 fw-bold mb-3">${escapeHtml(p.full_name)}</h3>
            <dl class="row mb-0">
                <dt class="col-5 text-muted fw-normal">Email</dt>
                <dd class="col-7">${escapeHtml(p.email)}</dd>
                <dt class="col-5 text-muted fw-normal">Class</dt>
                <dd class="col-7">${escapeHtml(p.class_name)}</dd>
                <dt class="col-5 text-muted fw-normal">Roll No.</dt>
                <dd class="col-7">${escapeHtml(p.roll_number)}</dd>
                <dt class="col-5 text-muted fw-normal">Guardian Phone</dt>
                <dd class="col-7 mb-0">${escapeHtml(p.guardian_phone || '-')}</dd>
            </dl>
        `;
    } catch (err) {
        console.error('Error loading profile:', err);
        card.innerHTML = '<p class="text-muted mb-0">Profile not available.</p>';
        showAlert('Could not load your profile: ' + err.message);
    }
}

function statusBadge(status) {
    if (status === 'present') {
        return '<span class="badge bg-success">Present</span>';
    } else if (status === 'late') {
        return '<span class="badge bg-warning text-dark">Late</span>';
    } else if (status === 'absent') {
        return '<span class="badge bg-danger">Absent</span>';
    }
    return `<span class="badge bg-secondary">${escapeHtml(status)}</span>`;
}

function summaryBox(label, value) {
    return `
        <div class="col-6 col-md-3">
            <div class="border rounded p-2 text-center h-100">
                <div class="text-muted small">${label}</div>
                <div class="h5 fw-bold mb-0">${value}</div>
            </div>
        </div>
    `;
}

async function loadAttendance() {
    const summary = document.getElementById('attendanceSummary');
    const tbody = document.getElementById('attendanceTableBody');
    try {
        const data = await fetchJSON('/api/my-attendance');
        const records = (data && data.records) || [];
        const totalDays = data.total_days || 0;
        const presentDays = data.present_days || 0;
        const percentage = data.attendance_percentage || 0;

        // present_days already counts late as attended
        let absentDays = 0;
        for (const rec of records) {
            if (rec.status === 'absent') {
                absentDays++;
            }
        }

        summary.innerHTML =
            summaryBox('Attendance', percentage.toFixed(1) + '%') +
            summaryBox('Days Attended', presentDays) +
            summaryBox('Days Absent', absentDays) +
            summaryBox('Total Days', totalDays);

        if (records.length === 0) {
            tbody.innerHTML = '<tr><td colspan="2" class="text-center text-muted py-3">No attendance has been recorded yet.</td></tr>';
            return;
        }

        tbody.innerHTML = records.map(rec => `
            <tr>
                <td>${escapeHtml(rec.date)}</td>
                <td>${statusBadge(rec.status)}</td>
            </tr>
        `).join('');
    } catch (err) {
        console.error('Error loading attendance:', err);
        summary.innerHTML = '<div class="col-12 text-muted">Attendance summary not available.</div>';
        tbody.innerHTML = '<tr><td colspan="2" class="text-center text-muted py-3">Attendance records not available.</td></tr>';
        showAlert('Could not load your attendance: ' + err.message);
    }
}

function scoreCell(mark) {
    if (!mark) {
        return '<span class="text-muted">-</span>';
    }
    return `${mark.score} <span class="badge bg-light text-dark border ms-1">${escapeHtml(mark.letter_grade)}</span>`;
}

async function loadMarks() {
    const tbody = document.getElementById('marksTableBody');
    const summary = document.getElementById('reportSummary');
    try {
        const marks = (await fetchJSON('/api/my-marks')) || [];

        if (marks.length === 0) {
            tbody.innerHTML = '<tr><td colspan="4" class="text-center text-muted py-3">No exam marks have been published yet.</td></tr>';
            summary.textContent = '';
            return;
        }

        // one row per subject with midterm and final side by side
        const subjects = [];
        const bySubject = {};
        let total = 0;
        for (const m of marks) {
            if (!bySubject[m.subject_id]) {
                bySubject[m.subject_id] = { name: m.subject_name, midterm: null, final: null };
                subjects.push(m.subject_id);
            }
            bySubject[m.subject_id][m.exam_type] = m;
            total += m.score;
        }

        tbody.innerHTML = subjects.map(id => {
            const s = bySubject[id];
            let avgCell = '<span class="text-muted">-</span>';
            if (s.midterm && s.final) {
                const avg = (s.midterm.score + s.final.score) / 2;
                avgCell = `${avg.toFixed(1)} <span class="badge bg-light text-dark border ms-1">${letterGrade(avg)}</span>`;
            }
            return `
                <tr>
                    <td>${escapeHtml(s.name)}</td>
                    <td>${scoreCell(s.midterm)}</td>
                    <td>${scoreCell(s.final)}</td>
                    <td>${avgCell}</td>
                </tr>
            `;
        }).join('');

        const overall = total / marks.length;
        summary.innerHTML = `Overall average across ${marks.length} exam result(s) in ${subjects.length} subject(s): ` +
            `<strong class="text-dark">${overall.toFixed(1)}</strong> ` +
            `(<strong class="text-dark">${letterGrade(overall)}</strong>)`;
    } catch (err) {
        console.error('Error loading marks:', err);
        tbody.innerHTML = '<tr><td colspan="4" class="text-center text-muted py-3">Exam marks not available.</td></tr>';
        summary.textContent = '';
        showAlert('Could not load your marks: ' + err.message);
    }
}
