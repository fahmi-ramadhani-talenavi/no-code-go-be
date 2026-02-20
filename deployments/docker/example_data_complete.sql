-- =====================================================
-- CONTOH DATA LENGKAP - REMAKE FORM BUILDER
-- =====================================================
-- 1. Form Standalone (Single Form)
-- 2. Form Multi-Step (4 Wizard Steps) dengan Master Data
-- 3. Workflow Configuration
-- 4. Plugin System untuk Custom Formulas
-- =====================================================

-- =====================================================
-- 1. FORM STANDALONE - Employee Leave Request
-- =====================================================
-- Form cuti karyawan yang simple, single page

INSERT INTO forms (
    id, name, table_name, description, version, status, 
    is_multi_step, steps, fields, settings, workflow, 
    created_by, updated_by, created_at, updated_at, published_at
) VALUES (
    'form_leave_standalone_001',
    'Employee Leave Request',
    'form_employee_leave',
    'Form pengajuan cuti karyawan',
    '1.0.0',
    'FORM_STATUS_PUBLISHED',
    false,
    '[]',
    '[
        {
            "id": "f1",
            "name": "employee_name",
            "label": "Nama Karyawan",
            "type": "FIELD_TYPE_TEXT",
            "required": true,
            "order": 1,
            "col_span": 12,
            "validations": {"min_length": "3", "max_length": "100"},
            "placeholder": "Masukkan nama lengkap"
        },
        {
            "id": "f2",
            "name": "employee_id",
            "label": "NIK",
            "type": "FIELD_TYPE_TEXT",
            "required": true,
            "order": 2,
            "col_span": 6,
            "validations": {"pattern": "^[0-9]{16}$"},
            "placeholder": "16 digit NIK"
        },
        {
            "id": "f3",
            "name": "department",
            "label": "Departemen",
            "type": "FIELD_TYPE_SELECT",
            "required": true,
            "order": 3,
            "col_span": 6,
            "choices": ["IT", "HR", "Finance", "Marketing", "Operations", "Sales"]
        },
        {
            "id": "f4",
            "name": "leave_type",
            "label": "Jenis Cuti",
            "type": "FIELD_TYPE_RADIO",
            "required": true,
            "order": 4,
            "col_span": 12,
            "choices": [
                "Annual Leave (Cuti Tahunan)",
                "Sick Leave (Cuti Sakit)",
                "Maternity Leave (Cuti Melahirkan)",
                "Unpaid Leave (Cuti Tanpa Upah)",
                "Compassionate Leave (Cuti Kematian)",
                "Marriage Leave (Cuti Pernikahan)"
            ]
        },
        {
            "id": "f5",
            "name": "start_date",
            "label": "Tanggal Mulai",
            "type": "FIELD_TYPE_DATE",
            "required": true,
            "order": 5,
            "col_span": 6,
            "validations": {"min_date": "today"}
        },
        {
            "id": "f6",
            "name": "end_date",
            "label": "Tanggal Selesai",
            "type": "FIELD_TYPE_DATE",
            "required": true,
            "order": 6,
            "col_span": 6,
            "validations": {"min_date": "start_date"}
        },
        {
            "id": "f7",
            "name": "total_days",
            "label": "Total Hari",
            "type": "FIELD_TYPE_NUMBER",
            "required": true,
            "order": 7,
            "col_span": 4,
            "readonly": true,
            "calculation": "DATEDIFF(end_date, start_date) + 1"
        },
        {
            "id": "f8",
            "name": "remaining_leave",
            "label": "Sisa Cuti",
            "type": "FIELD_TYPE_NUMBER",
            "required": false,
            "order": 8,
            "col_span": 4,
            "readonly": true,
            "plugin": "calculate_remaining_leave"
        },
        {
            "id": "f9",
            "name": "reason",
            "label": "Alasan Pengajuan Cuti",
            "type": "FIELD_TYPE_TEXTAREA",
            "required": true,
            "order": 9,
            "col_span": 12,
            "validations": {"min_length": "10", "max_length": "500"}
        },
        {
            "id": "f10",
            "name": "emergency_contact",
            "label": "Kontak Darurat",
            "type": "FIELD_TYPE_TEXT",
            "required": false,
            "order": 10,
            "col_span": 12,
            "placeholder": "Nomor HP yang bisa dihubungi"
        },
        {
            "id": "f11",
            "name": "attachment",
            "label": "Lampiran (jika ada)",
            "type": "FIELD_TYPE_FILE",
            "required": false,
            "order": 11,
            "col_span": 12,
            "options": {"allowed_types": "pdf,jpg,png", "max_size": "2MB"}
        },
        {
            "id": "f12",
            "name": "handover_notes",
            "label": "Catatan Serah Terima Pekerjaan",
            "type": "FIELD_TYPE_TEXTAREA",
            "required": false,
            "order": 12,
            "col_span": 12,
            "conditional_logic": {"show_if": "leave_type", "equals": "Annual Leave (Cuti Tahunan)"}
        }
    ]',
    '{"show_progress_bar": "false", "auto_save": "true", "submit_action": "show_message", "thank_you_message": "Pengajuan cuti Anda telah berhasil dikirim. Atasan Anda akan segera meninjau."}',
    '{
        "enabled": true,
        "states": [
            {"id": "ws1", "name": "Draft", "is_initial": true},
            {"id": "ws2", "name": "Submitted", "is_initial": false},
            {"id": "ws3", "name": "Manager Approval", "is_initial": false},
            {"id": "ws4", "name": "HR Approval", "is_initial": false},
            {"id": "ws5", "name": "Approved", "is_final": true},
            {"id": "ws6", "name": "Rejected", "is_final": true}
        ],
        "transitions": [
            {"id": "t1", "name": "Submit", "from_state_id": "ws1", "to_state_id": "ws2"},
            {"id": "t2", "name": "Send to Manager", "from_state_id": "ws2", "to_state_id": "ws3"},
            {"id": "t3", "name": "Manager Approve", "from_state_id": "ws3", "to_state_id": "ws4"},
            {"id": "t4", "name": "Manager Reject", "from_state_id": "ws3", "to_state_id": "ws6"},
            {"id": "t5", "name": "HR Approve", "from_state_id": "ws4", "to_state_id": "ws5"},
            {"id": "t6", "name": "HR Reject", "from_state_id": "ws4", "to_state_id": "ws6"}
        ]
    }',
    'system',
    'system',
    NOW(),
    NOW(),
    NOW()
);

-- =====================================================
-- 2. FORM MULTI-STEP - Student Registration (4 Steps)
-- =====================================================
-- Form pendaftaran siswa dengan 4 wizard steps
-- Menggunakan master data reference by TEXT (bukan ID)

-- 2.1 Master Data Tables (Referensi by Text)
CREATE TABLE IF NOT EXISTS master_religion (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(10),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS master_nationality (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(5),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS master_occupation (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    category VARCHAR(50),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS master_school_origin (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    address TEXT,
    city VARCHAR(100),
    province VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 2.2 Insert Master Data
INSERT INTO master_religion (id, name, code) VALUES
('rel_001', 'Islam', 'ISL'),
('rel_002', 'Kristen Protestan', 'KRP'),
('rel_003', 'Kristen Katolik', 'KTK'),
('rel_004', 'Hindu', 'HND'),
('rel_005', 'Buddha', 'BDH'),
('rel_006', 'Konghucu', 'KHC'),
('rel_007', 'Kepercayaan', 'KPC');

INSERT INTO master_nationality (id, name, code) VALUES
('nat_001', 'Indonesia', 'IDN'),
('nat_002', 'Malaysia', 'MYS'),
('nat_003', 'Singapore', 'SGP'),
('nat_004', 'United States', 'USA'),
('nat_005', 'Australia', 'AUS'),
('nat_006', 'Japan', 'JPN'),
('nat_007', 'South Korea', 'KOR'),
('nat_008', 'China', 'CHN'),
('nat_009', 'India', 'IND'),
('nat_010', 'Other', 'OTH');

INSERT INTO master_occupation (id, name, category) VALUES
('occ_001', 'PNS (Pegawai Negeri Sipil)', 'Government'),
('occ_002', 'TNI/Polri', 'Military'),
('occ_003', 'Swasta - Karyawan', 'Private'),
('occ_004', 'Wiraswasta/Pengusaha', 'Business'),
('occ_005', 'Petani', 'Agriculture'),
('occ_006', 'Nelayan', 'Fishery'),
('occ_007', 'Buruh', 'Labor'),
('occ_008', 'Pensiunan', 'Retired'),
('occ_009', 'Ibu Rumah Tangga', 'Homemaker'),
('occ_010', 'Lainnya', 'Other');

INSERT INTO master_school_origin (id, name, city, province) VALUES
('sch_001', 'SMP Negeri 1 Jakarta', 'Jakarta', 'DKI Jakarta'),
('sch_002', 'SMP Negeri 2 Bandung', 'Bandung', 'Jawa Barat'),
('sch_003', 'SMP Negeri 3 Surabaya', 'Surabaya', 'Jawa Timur'),
('sch_004', 'SMP Negeri 1 Yogyakarta', 'Yogyakarta', 'DI Yogyakarta'),
('sch_005', 'SMP Negeri 5 Semarang', 'Semarang', 'Jawa Tengah'),
('sch_006', 'SMP Islam Al-Azhar', 'Jakarta', 'DKI Jakarta'),
('sch_007', 'SMP Kristen Petra', 'Surabaya', 'Jawa Timur'),
('sch_008', 'SMP Katolik Santa Maria', 'Bandung', 'Jawa Barat');

-- 2.3 Form Pendaftaran Siswa (4 Steps)
INSERT INTO forms (
    id, name, table_name, description, version, status,
    is_multi_step, steps, fields, settings, workflow,
    created_by, updated_by, created_at, updated_at, published_at
) VALUES (
    'form_student_registration_002',
    'Student Registration Form',
    'form_student_registration',
    'Form pendaftaran siswa baru - 4 langkah wizard',
    '1.0.0',
    'FORM_STATUS_PUBLISHED',
    true,
    '[
        {
            "id": "step1",
            "title": "Data Pribadi",
            "description": "Isi data pribadi siswa",
            "order": 1,
            "optional": false
        },
        {
            "id": "step2",
            "title": "Data Orang Tua",
            "description": "Isi data orang tua/wali",
            "order": 2,
            "optional": false
        },
        {
            "id": "step3",
            "title": "Data Akademik",
            "description": "Isi data pendidikan sebelumnya",
            "order": 3,
            "optional": false
        },
        {
            "id": "step4",
            "title": "Dokumen & Konfirmasi",
            "description": "Upload dokumen dan konfirmasi",
            "order": 4,
            "optional": false
        }
    ]',
    '[
        {"id": "f1", "name": "full_name", "label": "Nama Lengkap", "type": "FIELD_TYPE_TEXT", "required": true, "order": 1, "step_id": "step1", "col_span": 12, "validations": {"min_length": "5", "max_length": "200"}},
        {"id": "f2", "name": "nickname", "label": "Nama Panggilan", "type": "FIELD_TYPE_TEXT", "required": false, "order": 2, "step_id": "step1", "col_span": 6},
        {"id": "f3", "name": "nisn", "label": "NISN", "type": "FIELD_TYPE_TEXT", "required": true, "order": 3, "step_id": "step1", "col_span": 6, "validations": {"pattern": "^[0-9]{10}$", "message": "NISN harus 10 digit angka"}},
        {"id": "f4", "name": "birth_place", "label": "Tempat Lahir", "type": "FIELD_TYPE_TEXT", "required": true, "order": 4, "step_id": "step1", "col_span": 6},
        {"id": "f5", "name": "birth_date", "label": "Tanggal Lahir", "type": "FIELD_TYPE_DATE", "required": true, "order": 5, "step_id": "step1", "col_span": 6, "validations": {"max_date": "today"}},
        {"id": "f6", "name": "gender", "label": "Jenis Kelamin", "type": "FIELD_TYPE_RADIO", "required": true, "order": 6, "step_id": "step1", "col_span": 12, "choices": ["Laki-laki", "Perempuan"]},
        {"id": "f7", "name": "religion", "label": "Agama", "type": "FIELD_TYPE_SELECT", "required": true, "order": 7, "step_id": "step1", "col_span": 6, "choices": ["Islam", "Kristen Protestan", "Kristen Katolik", "Hindu", "Buddha", "Konghucu", "Kepercayaan"], "reference": {"table": "master_religion", "field": "name"}},
        {"id": "f8", "name": "nationality", "label": "Kewarganegaraan", "type": "FIELD_TYPE_SELECT", "required": true, "order": 8, "step_id": "step1", "col_span": 6, "choices": ["Indonesia", "Malaysia", "Singapore", "United States", "Australia", "Japan", "South Korea", "China", "India", "Other"], "reference": {"table": "master_nationality", "field": "name"}},
        {"id": "f9", "name": "blood_type", "label": "Golongan Darah", "type": "FIELD_TYPE_SELECT", "required": false, "order": 9, "step_id": "step1", "col_span": 4, "choices": ["A", "B", "AB", "O", "-"]},
        {"id": "f10", "name": "height", "label": "Tinggi Badan (cm)", "type": "FIELD_TYPE_NUMBER", "required": false, "order": 10, "step_id": "step1", "col_span": 4},
        {"id": "f11", "name": "weight", "label": "Berat Badan (kg)", "type": "FIELD_TYPE_NUMBER", "required": false, "order": 11, "step_id": "step1", "col_span": 4},
        {"id": "f12", "name": "address", "label": "Alamat Lengkap", "type": "FIELD_TYPE_TEXTAREA", "required": true, "order": 12, "step_id": "step1", "col_span": 12, "validations": {"min_length": "10", "max_length": "500"}},
        {"id": "f13", "name": "province", "label": "Provinsi", "type": "FIELD_TYPE_SELECT", "required": true, "order": 13, "step_id": "step1", "col_span": 6, "choices": ["DKI Jakarta", "Jawa Barat", "Jawa Tengah", "Jawa Timur", "DI Yogyakarta", "Banten", "Sumatera Utara", "Sumatera Barat", "Sulawesi Selatan", "Bali"]},
        {"id": "f14", "name": "city", "label": "Kota/Kabupaten", "type": "FIELD_TYPE_TEXT", "required": true, "order": 14, "step_id": "step1", "col_span": 6},
        {"id": "f15", "name": "postal_code", "label": "Kode Pos", "type": "FIELD_TYPE_TEXT", "required": true, "order": 15, "step_id": "step1", "col_span": 4, "validations": {"pattern": "^[0-9]{5}$"}},
        {"id": "f16", "name": "phone", "label": "Nomor Telepon", "type": "FIELD_TYPE_PHONE", "required": false, "order": 16, "step_id": "step1", "col_span": 4},
        {"id": "f17", "name": "email", "label": "Email Siswa", "type": "FIELD_TYPE_EMAIL", "required": false, "order": 17, "step_id": "step1", "col_span": 4, "validations": {"min_age": "13"}},
        
        {"id": "f18", "name": "father_name", "label": "Nama Ayah", "type": "FIELD_TYPE_TEXT", "required": true, "order": 18, "step_id": "step2", "col_span": 12},
        {"id": "f19", "name": "father_birth_date", "label": "Tanggal Lahir Ayah", "type": "FIELD_TYPE_DATE", "required": false, "order": 19, "step_id": "step2", "col_span": 6},
        {"id": "f20", "name": "father_education", "label": "Pendidikan Ayah", "type": "FIELD_TYPE_SELECT", "required": true, "order": 20, "step_id": "step2", "col_span": 6, "choices": ["SD", "SMP", "SMA", "D3", "S1", "S2", "S3"]},
        {"id": "f21", "name": "father_occupation", "label": "Pekerjaan Ayah", "type": "FIELD_TYPE_SELECT", "required": true, "order": 21, "step_id": "step2", "col_span": 6, "choices": ["PNS (Pegawai Negeri Sipil)", "TNI/Polri", "Swasta - Karyawan", "Wiraswasta/Pengusaha", "Petani", "Nelayan", "Buruh", "Pensiunan", "Lainnya"], "reference": {"table": "master_occupation", "field": "name"}},
        {"id": "f22", "name": "father_income", "label": "Penghasilan Ayah (per bulan)", "type": "FIELD_TYPE_SELECT", "required": true, "order": 22, "step_id": "step2", "col_span": 6, "choices": ["< Rp 2.000.000", "Rp 2.000.000 - Rp 5.000.000", "Rp 5.000.000 - Rp 10.000.000", "Rp 10.000.000 - Rp 20.000.000", "> Rp 20.000.000"]},
        {"id": "f23", "name": "father_phone", "label": "Nomor HP Ayah", "type": "FIELD_TYPE_PHONE", "required": true, "order": 23, "step_id": "step2", "col_span": 6},
        {"id": "f24", "name": "father_email", "label": "Email Ayah", "type": "FIELD_TYPE_EMAIL", "required": false, "order": 24, "step_id": "step2", "col_span": 6},
        {"id": "f25", "name": "mother_name", "label": "Nama Ibu", "type": "FIELD_TYPE_TEXT", "required": true, "order": 25, "step_id": "step2", "col_span": 12},
        {"id": "f26", "name": "mother_birth_date", "label": "Tanggal Lahir Ibu", "type": "FIELD_TYPE_DATE", "required": false, "order": 26, "step_id": "step2", "col_span": 6},
        {"id": "f27", "name": "mother_education", "label": "Pendidikan Ibu", "type": "FIELD_TYPE_SELECT", "required": true, "order": 27, "step_id": "step2", "col_span": 6, "choices": ["SD", "SMP", "SMA", "D3", "S1", "S2", "S3"]},
        {"id": "f28", "name": "mother_occupation", "label": "Pekerjaan Ibu", "type": "FIELD_TYPE_SELECT", "required": true, "order": 28, "step_id": "step2", "col_span": 6, "choices": ["PNS (Pegawai Negeri Sipil)", "TNI/Polri", "Swasta - Karyawan", "Wiraswasta/Pengusaha", "Petani", "Nelayan", "Buruh", "Ibu Rumah Tangga", "Pensiunan", "Lainnya"], "reference": {"table": "master_occupation", "field": "name"}},
        {"id": "f29", "name": "mother_income", "label": "Penghasilan Ibu (per bulan)", "type": "FIELD_TYPE_SELECT", "required": true, "order": 29, "step_id": "step2", "col_span": 6, "choices": ["< Rp 2.000.000", "Rp 2.000.000 - Rp 5.000.000", "Rp 5.000.000 - Rp 10.000.000", "Rp 10.000.000 - Rp 20.000.000", "> Rp 20.000.000", "Tidak berpenghasilan"]},
        {"id": "f30", "name": "mother_phone", "label": "Nomor HP Ibu", "type": "FIELD_TYPE_PHONE", "required": true, "order": 30, "step_id": "step2", "col_span": 6},
        {"id": "f31", "name": "mother_email", "label": "Email Ibu", "type": "FIELD_TYPE_EMAIL", "required": false, "order": 31, "step_id": "step2", "col_span": 6},
        {"id": "f32", "name": "guardian_name", "label": "Nama Wali (jika ada)", "type": "FIELD_TYPE_TEXT", "required": false, "order": 32, "step_id": "step2", "col_span": 12, "conditional_logic": {"show_if": "has_guardian", "equals": "Yes"}},
        {"id": "f33", "name": "has_guardian", "label": "Apakah siswa memiliki wali?", "type": "FIELD_TYPE_RADIO", "required": true, "order": 33, "step_id": "step2", "col_span": 12, "choices": ["Yes", "No"], "default_value": "No"},
        
        {"id": "f34", "name": "previous_school", "label": "Nama Sekolah Asal", "type": "FIELD_TYPE_TEXT", "required": true, "order": 34, "step_id": "step3", "col_span": 12, "reference": {"table": "master_school_origin", "field": "name"}},
        {"id": "f35", "name": "previous_school_city", "label": "Kota Sekolah", "type": "FIELD_TYPE_TEXT", "required": true, "order": 35, "step_id": "step3", "col_span": 6},
        {"id": "f36", "name": "previous_school_province", "label": "Provinsi Sekolah", "type": "FIELD_TYPE_TEXT", "required": true, "order": 36, "step_id": "step3", "col_span": 6},
        {"id": "f37", "name": "graduation_year", "label": "Tahun Lulus", "type": "FIELD_TYPE_NUMBER", "required": true, "order": 37, "step_id": "step3", "col_span": 4, "validations": {"min_value": "2020", "max_value": "2026"}},
        {"id": "f38", "name": "un_score", "label": "Nilai Rata-rata Ujian Nasional", "type": "FIELD_TYPE_DECIMAL", "required": true, "order": 38, "step_id": "step3", "col_span": 4, "precision": 4, "scale": 2, "validations": {"min_value": "0", "max_value": "100"}},
        {"id": "f39", "name": "achievement", "label": "Prestasi yang Pernah Diraih", "type": "FIELD_TYPE_TEXTAREA", "required": false, "order": 39, "step_id": "step3", "col_span": 12, "placeholder": "Sebutkan prestasi akademik/non-akademik"},
        {"id": "f40", "name": "preferred_major", "label": "Jurusan yang Diminati", "type": "FIELD_TYPE_SELECT", "required": true, "order": 40, "step_id": "step3", "col_span": 6, "choices": ["IPA", "IPS", "Bahasa", "IPA - Kedokteran", "IPA - Teknik", "IPA - MIPA", "IPS - Ekonomi", "IPS - Sosiologi"]},
        {"id": "f41", "name": "extracurricular", "label": "Ekstrakurikuler yang Diminati", "type": "FIELD_TYPE_MULTI_SELECT", "required": false, "order": 41, "step_id": "step3", "col_span": 12, "choices": ["Pramuka", "PMR", "Basket", "Futsal", "Badminton", "Musik", "Teater", "Jurnalistik", "Robotik", "Coding", "Fotografi", "Tari"]},
        {"id": "f42", "name": "has_scholarship", "label": "Apakah mendaftar beasiswa?", "type": "FIELD_TYPE_RADIO", "required": true, "order": 42, "step_id": "step3", "col_span": 12, "choices": ["Yes", "No"], "default_value": "No"},
        {"id": "f43", "name": "scholarship_type", "label": "Jenis Beasiswa", "type": "FIELD_TYPE_SELECT", "required": false, "order": 43, "step_id": "step3", "col_span": 12, "choices": ["Prestasi Akademik", "Prestasi Olahraga", "Prestasi Seni", "Tidak Mampu"], "conditional_logic": {"show_if": "has_scholarship", "equals": "Yes"}},
        
        {"id": "f44", "name": "student_photo", "label": "Foto Siswa (3x4)", "type": "FIELD_TYPE_FILE", "required": true, "order": 44, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "jpg,png", "max_size": "1MB"}},
        {"id": "f45", "name": "birth_certificate", "label": "Scan Akta Kelahiran", "type": "FIELD_TYPE_FILE", "required": true, "order": 45, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "pdf,jpg", "max_size": "2MB"}},
        {"id": "f46", "name": "family_card", "label": "Scan Kartu Keluarga", "type": "FIELD_TYPE_FILE", "required": true, "order": 46, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "pdf,jpg", "max_size": "2MB"}},
        {"id": "f47", "name": "report_card", "label": "Scan Raport Semester Terakhir", "type": "FIELD_TYPE_FILE", "required": true, "order": 47, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "pdf", "max_size": "5MB"}},
        {"id": "f48", "name": "un_certificate", "label": "Scan SKL/Ijazah", "type": "FIELD_TYPE_FILE", "required": false, "order": 48, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "pdf,jpg", "max_size": "2MB"}},
        {"id": "f49", "name": "achievement_certificate", "label": "Scan Sertifikat Prestasi", "type": "FIELD_TYPE_FILE", "required": false, "order": 49, "step_id": "step4", "col_span": 6, "options": {"allowed_types": "pdf,jpg", "max_size": "5MB"}, "conditional_logic": {"show_if": "achievement", "not_empty": true}},
        {"f50", "name": "agreement", "label": "Saya menyatakan bahwa data yang diisi adalah benar dan dapat dipertanggungjawabkan", "type": "FIELD_TYPE_CHECKBOX", "required": true, "order": 50, "step_id": "step4", "col_span": 12, "choices": ["Saya setuju"]}
    ]',
    '{"show_progress_bar": "true", "show_page_transitions": "true", "allow_backwards": "true", "auto_save": "true", "submit_action": "redirect", "redirect_url": "/registration/success"}',
    '{
        "enabled": true,
        "states": [
            {"id": "ws1", "name": "Draft", "is_initial": true},
            {"id": "ws2", "name": "Submitted", "is_initial": false},
            {"id": "ws3", "name": "Verification", "is_initial": false},
            {"id": "ws4", "name": "Written Test", "is_initial": false},
            {"id": "ws5", "name": "Interview", "is_initial": false},
            {"id": "ws6", "name": "Accepted", "is_final": true},
            {"id": "ws7", "name": "Rejected", "is_final": true},
            {"id": "ws8", "name": "Waitlist", "is_final": false}
        ],
        "transitions": [
            {"id": "t1", "name": "Submit Application", "from_state_id": "ws1", "to_state_id": "ws2"},
            {"id": "t2", "name": "Verify Documents", "from_state_id": "ws2", "to_state_id": "ws3"},
            {"id": "t3", "name": "Documents Incomplete", "from_state_id": "ws3", "to_state_id": "ws2"},
            {"id": "t4", "name": "Invite to Written Test", "from_state_id": "ws3", "to_state_id": "ws4"},
            {"id": "t5", "name": "Written Test Passed", "from_state_id": "ws4", "to_state_id": "ws5"},
            {"id": "t6", "name": "Written Test Failed", "from_state_id": "ws4", "to_state_id": "ws7"},
            {"id": "t7", "name": "Interview Passed", "from_state_id": "ws5", "to_state_id": "ws6"},
            {"id": "t8", "name": "Interview Failed", "from_state_id": "ws5", "to_state_id": "ws7"},
            {"id": "t9", "name": "Put on Waitlist", "from_state_id": "ws5", "to_state_id": "ws8"}
        ]
    }',
    'system',
    'system',
    NOW(),
    NOW(),
    NOW()
);

-- =====================================================
-- 3. WORKFLOW CONFIGURATION TABLE
-- =====================================================

CREATE TABLE IF NOT EXISTS workflows (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    form_id VARCHAR(36),
    is_active BOOLEAN DEFAULT true,
    config JSON DEFAULT (JSON_OBJECT()),
    created_by VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workflow_states (
    id VARCHAR(36) PRIMARY KEY,
    workflow_id VARCHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    order_index INT NOT NULL,
    is_initial BOOLEAN DEFAULT false,
    is_final BOOLEAN DEFAULT false,
    color VARCHAR(20),
    icon VARCHAR(50),
    assignee_role VARCHAR(100),
    assignee_user VARCHAR(255),
    sla_hours INT,
    auto_transition_after INT,
    notifications JSON DEFAULT (JSON_ARRAY()),
    actions JSON DEFAULT (JSON_ARRAY()),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS workflow_transitions (
    id VARCHAR(36) PRIMARY KEY,
    workflow_id VARCHAR(36) NOT NULL,
    from_state_id VARCHAR(36) NOT NULL,
    to_state_id VARCHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    conditions JSON DEFAULT (JSON_ARRAY()),
    allowed_roles JSON DEFAULT (JSON_ARRAY()),
    requires_approval BOOLEAN DEFAULT false,
    approval_count INT DEFAULT 1,
    notifications JSON DEFAULT (JSON_ARRAY()),
    actions JSON DEFAULT (JSON_ARRAY()),
    plugin_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE,
    FOREIGN KEY (from_state_id) REFERENCES workflow_states(id) ON DELETE CASCADE,
    FOREIGN KEY (to_state_id) REFERENCES workflow_states(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS workflow_instances (
    id VARCHAR(36) PRIMARY KEY,
    workflow_id VARCHAR(36) NOT NULL,
    submission_id VARCHAR(36) NOT NULL,
    current_state_id VARCHAR(36),
    status VARCHAR(50) DEFAULT 'active',
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP NULL,
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE,
    FOREIGN KEY (current_state_id) REFERENCES workflow_states(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS workflow_logs (
    id VARCHAR(36) PRIMARY KEY,
    workflow_instance_id VARCHAR(36) NOT NULL,
    from_state_id VARCHAR(36),
    to_state_id VARCHAR(36) NOT NULL,
    transition_id VARCHAR(36),
    performed_by VARCHAR(255),
    performed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    comment TEXT,
    metadata JSON DEFAULT (JSON_OBJECT()),
    FOREIGN KEY (workflow_instance_id) REFERENCES workflow_instances(id) ON DELETE CASCADE
);

-- 3.1 Insert Workflow untuk Leave Request
INSERT INTO workflows (id, name, description, form_id, is_active, config, created_by) VALUES
('wf_leave_001', 'Leave Approval Workflow', 'Workflow persetujuan cuti karyawan', 'form_leave_standalone_001', true, '{
    "allow_parallel_approval": false,
    "require_all_approvers": false,
    "auto_escalate": true,
    "escalation_after_hours": 48,
    "allow_delegation": true,
    "notify_on_transition": true
}', 'system');

INSERT INTO workflow_states (id, workflow_id, name, order_index, is_initial, is_final, color, icon, assignee_role, sla_hours, notifications) VALUES
('ws_leave_001', 'wf_leave_001', 'Draft', 1, true, false, '#9E9E9E', 'draft', 'employee', NULL, '[]'),
('ws_leave_002', 'wf_leave_001', 'Submitted', 2, false, false, '#2196F3', 'send', 'employee', NULL, '[{"type": "email", "to": "manager", "template": "leave_submitted"}]'),
('ws_leave_003', 'wf_leave_001', 'Manager Approval', 3, false, false, '#FF9800', 'review', 'manager', 24, '[{"type": "email", "to": "manager", "template": "leave_pending_approval"}, {"type": "push", "to": "manager"}]'),
('ws_leave_004', 'wf_leave_001', 'HR Approval', 4, false, false, '#9C27B0', 'verified', 'hr', 24, '[{"type": "email", "to": "hr", "template": "leave_manager_approved"}]'),
('ws_leave_005', 'wf_leave_001', 'Approved', 5, false, true, '#4CAF50', 'check_circle', 'system', NULL, '[{"type": "email", "to": "employee", "template": "leave_approved"}]'),
('ws_leave_006', 'wf_leave_001', 'Rejected', 6, false, true, '#F44336', 'cancel', 'system', NULL, '[{"type": "email", "to": "employee", "template": "leave_rejected"}]');

INSERT INTO workflow_transitions (id, workflow_id, from_state_id, to_state_id, name, conditions, allowed_roles, requires_approval, notifications, actions) VALUES
('wt_leave_001', 'wf_leave_001', 'ws_leave_001', 'ws_leave_002', 'Submit', '[]', '["employee"]', false, '[]', '[{"type": "validate", "plugin": "validate_leave_balance"}]'),
('wt_leave_002', 'wf_leave_001', 'ws_leave_002', 'ws_leave_003', 'Send to Manager', '[]', '["system"]', false, '[]', '[]'),
('wt_leave_003', 'wf_leave_001', 'ws_leave_003', 'ws_leave_004', 'Manager Approve', '[{"field": "total_days", "operator": "<=", "value": "3"}]', '["manager"]', false, '[]', '[{"type": "plugin", "plugin": "auto_approve_short_leave"}]'),
('wt_leave_004', 'wf_leave_001', 'ws_leave_003', 'ws_leave_006', 'Manager Reject', '[]', '["manager"]', false, '[]', '[]'),
('wt_leave_005', 'wf_leave_001', 'ws_leave_003', 'ws_leave_004', 'Escalate to HR', '[{"field": "total_days", "operator": ">", "value": "3"}]', '["manager"]', false, '[]', '[]'),
('wt_leave_006', 'wf_leave_001', 'ws_leave_004', 'ws_leave_005', 'HR Approve', '[]', '["hr"]', false, '[]', '[{"type": "plugin", "plugin": "deduct_leave_balance"}]'),
('wt_leave_007', 'wf_leave_001', 'ws_leave_004', 'ws_leave_006', 'HR Reject', '[]', '["hr"]', false, '[]', '[]');

-- 3.2 Insert Workflow untuk Student Registration
INSERT INTO workflows (id, name, description, form_id, is_active, config, created_by) VALUES
('wf_student_002', 'Student Admission Workflow', 'Workflow penerimaan siswa baru', 'form_student_registration_002', true, '{
    "allow_parallel_approval": false,
    "require_all_approvers": true,
    "auto_escalate": true,
    "escalation_after_hours": 72,
    "allow_delegation": false,
    "notify_on_transition": true,
    "require_written_test": true,
    "require_interview": true,
    "min_un_score": 75.0
}', 'system');

INSERT INTO workflow_states (id, workflow_id, name, order_index, is_initial, is_final, color, icon, assignee_role, sla_hours, notifications, actions) VALUES
('ws_student_001', 'wf_student_002', 'Draft', 1, true, false, '#9E9E9E', 'edit', 'student', NULL, '[]', '[]'),
('ws_student_002', 'wf_student_002', 'Submitted', 2, false, false, '#2196F3', 'send', 'student', NULL, '[{"type": "email", "to": "parent", "template": "registration_submitted"}]', '[]'),
('ws_student_003', 'wf_student_002', 'Document Verification', 3, false, false, '#FF9800', 'fact_check', 'admin', 48, '[{"type": "email", "to": "admin", "template": "new_registration"}]', '[{"type": "plugin", "plugin": "validate_documents"}]'),
('ws_student_004', 'wf_student_002', 'Written Test', 4, false, false, '#9C27B0', 'assignment', 'student', 168, '[{"type": "sms", "to": "parent", "template": "test_schedule"}]', '[{"type": "plugin", "plugin": "schedule_test"}]'),
('ws_student_005', 'wf_student_002', 'Test Grading', 5, false, false, '#3F51B5', 'grading', 'teacher', 72, '[]', '[{"type": "plugin", "plugin": "calculate_test_score"}]'),
('ws_student_006', 'wf_student_002', 'Interview', 6, false, false, '#00BCD4', 'record_voice_over', 'student', 168, '[{"type": "email", "to": "parent", "template": "interview_schedule"}]', '[{"type": "plugin", "plugin": "schedule_interview"}]'),
('ws_student_007', 'wf_student_002', 'Interview Assessment', 7, false, false, '#0097A7', 'rate_review', 'interviewer', 72, '[]', '[{"type": "plugin", "plugin": "calculate_interview_score"}]'),
('ws_student_008', 'wf_student_002', 'Final Review', 8, false, false, '#795548', 'gavel', 'committee', 120, '[]', '[{"type": "plugin", "plugin": "calculate_final_score"}]'),
('ws_student_009', 'wf_student_002', 'Accepted', 9, false, true, '#4CAF50', 'school', 'system', NULL, '[{"type": "email", "to": "parent", "template": "acceptance_letter"}]', '[{"type": "plugin", "plugin": "generate_student_id"}]'),
('ws_student_010', 'wf_student_002', 'Rejected', 10, false, true, '#F44336', 'cancel', 'system', NULL, '[{"type": "email", "to": "parent", "template": "rejection_letter"}]', '[]'),
('ws_student_011', 'wf_student_002', 'Waitlist', 11, false, false, '#FFC107', 'schedule', 'system', NULL, '[{"type": "email", "to": "parent", "template": "waitlist_notification"}]', '[]');

INSERT INTO workflow_transitions (id, workflow_id, from_state_id, to_state_id, name, conditions, allowed_roles, requires_approval, notifications, actions, plugin_id) VALUES
('wt_student_001', 'wf_student_002', 'ws_student_001', 'ws_student_002', 'Submit Application', '[{"field": "agreement", "operator": "equals", "value": "Saya setuju"}]', '["student"]', false, '[]', '[]', NULL),
('wt_student_002', 'wf_student_002', 'ws_student_002', 'ws_student_003', 'Auto Verify', '[]', '["system"]', false, '[]', '[]', NULL),
('wt_student_003', 'wf_student_002', 'ws_student_003', 'ws_student_004', 'Documents Approved', '[{"field": "document_status", "operator": "equals", "value": "complete"}]', '["admin"]', false, '[]', '[]', 'plugin_validate_documents'),
('wt_student_004', 'wf_student_002', 'ws_student_003', 'ws_student_002', 'Documents Incomplete', '[{"field": "document_status", "operator": "equals", "value": "incomplete"}]', '["admin"]', false, '[]', '[]', NULL),
('wt_student_005', 'wf_student_002', 'ws_student_004', 'ws_student_005', 'Complete Test', '[]', '["student"]', false, '[]', '[]', 'plugin_test_scoring'),
('wt_student_006', 'wf_student_002', 'ws_student_005', 'ws_student_006', 'Test Passed', '[{"field": "test_score", "operator": ">=", "value": "70"}]', '["system"]', false, '[]', '[]', NULL),
('wt_student_007', 'wf_student_002', 'ws_student_005', 'ws_student_010', 'Test Failed', '[{"field": "test_score", "operator": "<", "value": "70"}]', '["system"]', false, '[]', '[]', NULL),
('wt_student_008', 'wf_student_002', 'ws_student_006', 'ws_student_007', 'Complete Interview', '[]', '["student"]', false, '[]', '[]', 'plugin_interview_scoring'),
('wt_student_009', 'wf_student_002', 'ws_student_007', 'ws_student_008', 'Submit Assessment', '[]', '["interviewer"]', false, '[]', '[]', NULL),
('wt_student_010', 'wf_student_002', 'ws_student_008', 'ws_student_009', 'Accept', '[{"field": "final_score", "operator": ">=", "value": "75"}]', '["committee"]', true, '[]', '[]', 'plugin_generate_student_id'),
('wt_student_011', 'wf_student_002', 'ws_student_008', 'ws_student_010', 'Reject', '[{"field": "final_score", "operator": "<", "value": "75"}]', '["committee"]', true, '[]', '[]', NULL),
('wt_student_012', 'wf_student_002', 'ws_student_008', 'ws_student_011', 'Waitlist', '[{"field": "final_score", "operator": ">=", "value": "70"}, {"field": "final_score", "operator": "<", "value": "75"}]', '["committee"]', true, '[]', '[]', NULL);

-- =====================================================
-- 4. PLUGIN SYSTEM - Custom Formulas & Business Logic
-- =====================================================

CREATE TABLE IF NOT EXISTS plugins (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    type VARCHAR(50) NOT NULL,  -- 'calculation', 'validation', 'action', 'trigger'
    category VARCHAR(100),
    code TEXT NOT NULL,         -- JavaScript/Python code atau expression
    input_fields JSON DEFAULT (JSON_ARRAY()),
    output_fields JSON DEFAULT (JSON_ARRAY()),
    config JSON DEFAULT (JSON_OBJECT()),
    is_active BOOLEAN DEFAULT true,
    version VARCHAR(20) DEFAULT '1.0.0',
    created_by VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS plugin_executions (
    id VARCHAR(36) PRIMARY KEY,
    plugin_id VARCHAR(36) NOT NULL,
    form_id VARCHAR(36),
    submission_id VARCHAR(36),
    workflow_id VARCHAR(36),
    workflow_instance_id VARCHAR(36),
    triggered_at VARCHAR(50),   -- 'on_submit', 'on_transition', 'on_field_change', 'scheduled'
    trigger_field VARCHAR(100),
    input_data JSON DEFAULT (JSON_OBJECT()),
    output_data JSON DEFAULT (JSON_OBJECT()),
    status VARCHAR(20) DEFAULT 'success',  -- 'success', 'failed', 'skipped'
    error_message TEXT,
    execution_time_ms INT,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    executed_by VARCHAR(255),
    FOREIGN KEY (plugin_id) REFERENCES plugins(id) ON DELETE CASCADE
);

-- 4.1 Plugin untuk Leave Request

-- Plugin: Hitung sisa cuti
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_calc_remaining_leave', 'Calculate Remaining Leave Balance', 'Menghitung sisa cuti karyawan berdasarkan jenis cuti dan total cuti tahunan', 'calculation', 'leave_management', '
-- JavaScript/Expression code
function calculate(inputs, context) {
    const employeeId = inputs.employee_id;
    const leaveType = inputs.leave_type;
    const totalDays = inputs.total_days;
    
    // Get employee leave balance from HR system
    const employee = context.getEmployee(employeeId);
    const annualLeave = employee.annual_leave_balance || 12;
    const sickLeave = employee.sick_leave_balance || 10;
    const otherLeave = employee.other_leave_balance || 5;
    
    let remaining = 0;
    
    if (leaveType.includes("Annual")) {
        remaining = annualLeave - totalDays;
    } else if (leaveType.includes("Sick")) {
        remaining = sickLeave - totalDays;
    } else {
        remaining = otherLeave - totalDays;
    }
    
    return {
        remaining_leave: remaining,
        is_sufficient: remaining >= 0,
        warning: remaining < 3 ? "Sisa cuti Anda tinggal sedikit" : null
    };
}
', '["employee_id", "leave_type", "total_days"]', '["remaining_leave", "is_sufficient", "warning"]', '{
    "cache_result": true,
    "cache_ttl": 3600,
    "require_auth": true,
    "log_execution": true
}', true, 'system');

-- Plugin: Validasi saldo cuti cukup
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_validate_leave_balance', 'Validate Leave Balance', 'Validasi apakah sisa cuti mencukupi untuk pengajuan', 'validation', 'leave_management', '
function validate(inputs, context) {
    const employeeId = inputs.employee_id;
    const leaveType = inputs.leave_type;
    const requestedDays = inputs.total_days;
    
    const employee = context.getEmployee(employeeId);
    let balance = 0;
    
    if (leaveType.includes("Annual")) {
        balance = employee.annual_leave_balance || 0;
    } else if (leaveType.includes("Sick")) {
        // Sick leave tidak terbatas dengan surat dokter
        return { valid: true, message: "Sick leave approved with doctor note" };
    } else {
        balance = employee.other_leave_balance || 0;
    }
    
    if (balance >= requestedDays) {
        return { valid: true, message: "Leave balance sufficient" };
    } else {
        return { 
            valid: false, 
            message: `Insufficient leave balance. Available: ${balance}, Requested: ${requestedDays}`,
            error_code: "INSUFFICIENT_LEAVE_BALANCE"
        };
    }
}
', '["employee_id", "leave_type", "total_days"]', '["valid", "message", "error_code"]', '{
    "block_on_error": true,
    "show_message": true
}', true, 'system');

-- Plugin: Auto approve untuk cuti pendek (<= 3 hari)
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_auto_approve_short_leave', 'Auto Approve Short Leave', 'Otomatis approve cuti untuk durasi <= 3 hari tanpa perlu approval manager', 'action', 'leave_management', '
function execute(inputs, context) {
    const totalDays = inputs.total_days;
    const leaveType = inputs.leave_type;
    const submissionId = inputs.submission_id;
    
    // Auto approve jika <= 3 hari dan bukan cuti khusus
    if (totalDays <= 3 && !leaveType.includes("Maternity") && !leaveType.includes("Unpaid")) {
        context.transitionSubmission(submissionId, "Approved");
        context.sendNotification("employee", "Your short leave has been auto-approved");
        
        return {
            auto_approved: true,
            message: `Leave auto-approved for ${totalDays} days`,
            next_state: "Approved"
        };
    }
    
    return {
        auto_approved: false,
        message: "Requires manager approval",
        next_state: "Manager Approval"
    };
}
', '["total_days", "leave_type", "submission_id"]', '["auto_approved", "message", "next_state"]', '{
    "enabled": true,
    "max_days": 3,
    "exclude_types": ["Maternity Leave", "Unpaid Leave"]
}', true, 'system');

-- Plugin: Kurangi saldo cuti saat approved
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_deduct_leave_balance', 'Deduct Leave Balance', 'Mengurangi saldo cuti karyawan setelah disetujui', 'action', 'leave_management', '
function execute(inputs, context) {
    const employeeId = inputs.employee_id;
    const leaveType = inputs.leave_type;
    const days = inputs.total_days;
    const startDate = inputs.start_date;
    const endDate = inputs.end_date;
    
    // Update HR system
    const result = context.deductLeave({
        employee_id: employeeId,
        leave_type: leaveType,
        days: days,
        start_date: startDate,
        end_date: endDate,
        reason: "Leave application approved"
    });
    
    if (result.success) {
        // Create calendar event
        context.createCalendarEvent({
            title: `Leave - ${inputs.employee_name}`,
            start: startDate,
            end: endDate,
            attendees: [employeeId, inputs.manager_id]
        });
        
        return {
            success: true,
            new_balance: result.new_balance,
            message: "Leave balance updated successfully"
        };
    }
    
    return {
        success: false,
        error: result.error
    };
}
', '["employee_id", "employee_name", "leave_type", "total_days", "start_date", "end_date", "manager_id"]', '["success", "new_balance", "message", "error"]', '{
    "sync_with_hr": true,
    "create_calendar_event": true,
    "notify_payroll": true
}', true, 'system');

-- 4.2 Plugin untuk Student Registration

-- Plugin: Validasi kelengkapan dokumen
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_validate_documents', 'Validate Document Completeness', 'Memvalidasi kelengkapan dan kualitas dokumen yang diupload', 'validation', 'admission', '
function validate(inputs, context) {
    const documents = inputs.documents || {};
    const requiredDocs = ["student_photo", "birth_certificate", "family_card", "report_card"];
    const missing = [];
    const invalid = [];
    
    requiredDocs.forEach(doc => {
        if (!documents[doc] || documents[doc].length === 0) {
            missing.push(doc);
        } else {
            // Validate file quality
            const file = documents[doc][0];
            if (file.size > 5 * 1024 * 1024) { // 5MB
                invalid.push({field: doc, reason: "File too large"});
            }
            if (file.type && !["image/jpeg", "image/png", "application/pdf"].includes(file.type)) {
                invalid.push({field: doc, reason: "Invalid file type"});
            }
        }
    });
    
    const isComplete = missing.length === 0 && invalid.length === 0;
    
    return {
        valid: isComplete,
        is_complete: isComplete,
        document_status: isComplete ? "complete" : "incomplete",
        missing_documents: missing,
        invalid_documents: invalid,
        message: isComplete ? "All documents complete" : `${missing.length} documents missing`
    };
}
', '["documents"]', '["valid", "is_complete", "document_status", "missing_documents", "invalid_documents", "message"]', '{
    "max_file_size": 5242880,
    "allowed_types": ["image/jpeg", "image/png", "application/pdf"],
    "require_all": true
}', true, 'system');

-- Plugin: Hitung nilai ujian
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_calculate_test_score', 'Calculate Written Test Score', 'Menghitung nilai ujian tertulis dari jawaban siswa', 'calculation', 'admission', '
function calculate(inputs, context) {
    const answers = inputs.answers || {};
    const testId = inputs.test_id;
    
    // Get correct answers from database
    const test = context.getTest(testId);
    const correctAnswers = test.correct_answers;
    const totalQuestions = test.total_questions;
    
    let correct = 0;
    let wrong = 0;
    let unanswered = 0;
    
    Object.keys(correctAnswers).forEach(qId => {
        const userAnswer = answers[qId];
        if (!userAnswer) {
            unanswered++;
        } else if (userAnswer === correctAnswers[qId]) {
            correct++;
        } else {
            wrong++;
        }
    });
    
    // Calculate score (correct / total * 100)
    const rawScore = (correct / totalQuestions) * 100;
    
    // Apply weighting if needed
    const weightedScore = rawScore * (test.weight || 1);
    
    return {
        test_score: parseFloat(weightedScore.toFixed(2)),
        correct_answers: correct,
        wrong_answers: wrong,
        unanswered: unanswered,
        total_questions: totalQuestions,
        percentage: parseFloat(rawScore.toFixed(2)),
        passed: weightedScore >= 70
    };
}
', '["test_id", "answers"]', '["test_score", "correct_answers", "wrong_answers", "unanswered", "total_questions", "percentage", "passed"]', '{
    "passing_score": 70,
    "negative_marking": false,
    "weight": 0.4
}', true, 'system');

-- Plugin: Hitung nilai interview
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_calculate_interview_score', 'Calculate Interview Score', 'Menghitung nilai interview berdasarkan kriteria penilaian', 'calculation', 'admission', '
function calculate(inputs, context) {
    const criteria = inputs.criteria || {};
    const weights = inputs.weights || {
        communication: 0.25,
        confidence: 0.20,
        knowledge: 0.25,
        attitude: 0.20,
        potential: 0.10
    };
    
    let totalScore = 0;
    let weightedScore = 0;
    
    Object.keys(criteria).forEach(key => {
        const score = criteria[key] || 0; // 0-100
        const weight = weights[key] || 0;
        totalScore += score;
        weightedScore += (score * weight);
    });
    
    const avgScore = totalScore / Object.keys(criteria).length;
    
    return {
        interview_score: parseFloat(weightedScore.toFixed(2)),
        average_score: parseFloat(avgScore.toFixed(2)),
        criteria_scores: criteria,
        passed: weightedScore >= 70,
        recommendation: weightedScore >= 80 ? "Highly Recommended" : weightedScore >= 70 ? "Recommended" : "Not Recommended"
    };
}
', '["criteria", "weights"]', '["interview_score", "average_score", "criteria_scores", "passed", "recommendation"]', '{
    "passing_score": 70,
    "default_weights": {
        "communication": 0.25,
        "confidence": 0.20,
        "knowledge": 0.25,
        "attitude": 0.20,
        "potential": 0.10
    }
}', true, 'system');

-- Plugin: Hitung nilai akhir
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_calculate_final_score', 'Calculate Final Admission Score', 'Menghitung nilai akhir penerimaan berdasarkan UN, tes tertulis, dan interview', 'calculation', 'admission', '
function calculate(inputs, context) {
    const unScore = inputs.un_score || 0;
    const testScore = inputs.test_score || 0;
    const interviewScore = inputs.interview_score || 0;
    const achievement = inputs.achievement_points || 0;
    
    // Weights
    const w_un = 0.30;      // 30% UN
    const w_test = 0.40;    // 40% Written Test
    const w_interview = 0.25; // 25% Interview
    const w_achievement = 0.05; // 5% Achievement
    
    const finalScore = (unScore * w_un) + 
                       (testScore * w_test) + 
                       (interviewScore * w_interview) + 
                       (achievement * w_achievement);
    
    const ranking = context.calculateRanking(finalScore, inputs.program);
    
    return {
        final_score: parseFloat(finalScore.toFixed(2)),
        un_component: parseFloat((unScore * w_un).toFixed(2)),
        test_component: parseFloat((testScore * w_test).toFixed(2)),
        interview_component: parseFloat((interviewScore * w_interview).toFixed(2)),
        achievement_component: parseFloat((achievement * w_achievement).toFixed(2)),
        ranking: ranking,
        recommended_program: ranking <= 50 ? "IPA" : ranking <= 100 ? "IPS" : "Bahasa",
        scholarship_eligible: finalScore >= 90 && ranking <= 10
    };
}
', '["un_score", "test_score", "interview_score", "achievement_points", "program"]', '["final_score", "un_component", "test_component", "interview_component", "achievement_component", "ranking", "recommended_program", "scholarship_eligible"]', '{
    "weights": {
        "un": 0.30,
        "test": 0.40,
        "interview": 0.25,
        "achievement": 0.05
    },
    "scholarship_threshold": 90,
    "scholarship_quota": 10
}', true, 'system');

-- Plugin: Generate NIS/NISN
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_generate_student_id', 'Generate Student ID Number', 'Membuat nomor induk siswa baru secara otomatis', 'action', 'admission', '
function execute(inputs, context) {
    const admissionYear = inputs.admission_year || new Date().getFullYear();
    const program = inputs.program || "GENERAL";
    const gender = inputs.gender;
    
    // Get next sequence number
    const sequence = context.getNextSequence("student_id", admissionYear);
    const seqStr = String(sequence).padStart(4, "0");
    
    // Format: YYYY-PPP-G-NNNN
    // YYYY = Year, PPP = Program, G = Gender, NNNN = Sequence
    const programCode = {
        "IPA": "101",
        "IPS": "102",
        "Bahasa": "103"
    }[program] || "100";
    
    const genderCode = gender === "Laki-laki" ? "L" : "P";
    
    const studentId = `${admissionYear}-${programCode}-${genderCode}-${seqStr}`;
    
    // Create student record
    context.createStudentRecord({
        student_id: studentId,
        submission_id: inputs.submission_id,
        status: "active"
    });
    
    return {
        student_id: studentId,
        nis: studentId,
        nisn: inputs.nisn, // Use existing NISN from form
        message: "Student ID generated successfully"
    };
}
', '["admission_year", "program", "gender", "submission_id", "nisn"]', '["student_id", "nis", "nisn", "message"]', '{
    "format": "YYYY-PPP-G-NNNN",
    "sequence_reset_yearly": true,
    "create_student_record": true
}', true, 'system');

-- 4.3 Plugin Umum - Custom Formula Engine

-- Plugin: Formula calculator (generic)
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_formula_calculator', 'Generic Formula Calculator', 'Kalkulator formula custom untuk berbagai keperluan', 'calculation', 'general', '
function calculate(inputs, context) {
    const formula = inputs.formula;
    const variables = inputs.variables || {};
    
    // Safe expression evaluation
    try {
        // Replace variables with values
        let expression = formula;
        Object.keys(variables).forEach(key => {
            expression = expression.replace(new RegExp(`\\{${key}\\}`, "g"), variables[key]);
        });
        
        // Safe eval (only allow math operations)
        const result = safeEvaluate(expression);
        
        return {
            result: result,
            formula: formula,
            variables: variables,
            success: true
        };
    } catch (error) {
        return {
            result: null,
            error: error.message,
            success: false
        };
    }
}

function safeEvaluate(expr) {
    // Only allow numbers, math operators, and Math functions
    if (!/^[0-9.+\\-*/()\\sMath.sincostanlogsqrtpow,]*$/.test(expr)) {
        throw new Error("Invalid expression");
    }
    return eval(expr);
}
', '["formula", "variables"]', '["result", "formula", "variables", "success", "error"]', '{
    "allow_functions": ["Math.sin", "Math.cos", "Math.tan", "Math.log", "Math.sqrt", "Math.pow"],
    "max_decimals": 4,
    "safe_mode": true
}', true, 'system');

-- Plugin: Conditional logic engine
INSERT INTO plugins (id, name, description, type, category, code, input_fields, output_fields, config, is_active, created_by) VALUES
('plugin_conditional_engine', 'Advanced Conditional Logic', 'Engine untuk conditional logic yang kompleks', 'trigger', 'general', '
function execute(inputs, context) {
    const conditions = inputs.conditions || [];
    const actions = inputs.actions || [];
    const formData = inputs.form_data || {};
    
    let allConditionsMet = true;
    const results = [];
    
    conditions.forEach(condition => {
        const field = condition.field;
        const operator = condition.operator;
        const value = condition.value;
        const actualValue = formData[field];
        
        let met = false;
        
        switch(operator) {
            case "equals": met = actualValue == value; break;
            case "not_equals": met = actualValue != value; break;
            case "greater_than": met = actualValue > value; break;
            case "less_than": met = actualValue < value; break;
            case "contains": met = actualValue && actualValue.includes(value); break;
            case "empty": met = !actualValue || actualValue === ""; break;
            case "not_empty": met = actualValue && actualValue !== ""; break;
        }
        
        if (!met) allConditionsMet = false;
        
        results.push({
            condition: condition,
            met: met,
            actual_value: actualValue
        });
    });
    
    // Execute actions if all conditions met
    const executedActions = [];
    if (allConditionsMet) {
        actions.forEach(action => {
            const result = context.executeAction(action, formData);
            executedActions.push(result);
        });
    }
    
    return {
        all_conditions_met: allConditionsMet,
        conditions_results: results,
        executed_actions: executedActions,
        should_execute: allConditionsMet
    };
}
', '["conditions", "actions", "form_data"]', '["all_conditions_met", "conditions_results", "executed_actions", "should_execute"]', '{
    "operators": ["equals", "not_equals", "greater_than", "less_than", "contains", "empty", "not_empty"],
    "action_types": ["show_field", "hide_field", "require_field", "set_value", "send_notification"]
}', true, 'system');

-- =====================================================
-- CONTOH SUBMISSION DATA
-- =====================================================

-- Submission untuk Leave Request
INSERT INTO form_employee_leave (
    id, employee_name, employee_id, department, leave_type, 
    start_date, end_date, total_days, remaining_leave, reason,
    emergency_contact, attachment, handover_notes,
    workflow_state_id, submitted_by, submitted_at, created_at, updated_at
) VALUES 
(
    'sub_leave_001',
    'John Doe',
    'EMP001',
    'IT',
    'Annual Leave (Cuti Tahunan)',
    ''2024-03-01'',
    ''2024-03-05'',
    5,
    7,
    'Butuh istirahat untuk pemulihan kesehatan dan waktu bersama keluarga',
    '081234567890',
    NULL,
    'Sedang mengerjakan project X, sudah dihandover ke team',
    ''ws_leave_003'',
    'john.doe@company.com',
    NOW() - INTERVAL ''5 days'',
    NOW() - INTERVAL ''5 days'',
    NOW() - INTERVAL ''3 days''
);

-- =====================================================
-- CATATAN PENTING
-- =====================================================
-- 1. Master data direferensi by TEXT (name), bukan ID
--    Contoh: religion = "Islam" (bukan rel_001)
--    Keuntungan: Kalau master data diubah/dihapus, form tetap valid
--
-- 2. Workflow dapat di-assign plugin untuk:
--    - Validation (sebelum transition)
--    - Calculation (hitung nilai/score)
--    - Action (setelah transition)
--    - Trigger (on field change)
--
-- 3. Plugin dapat digunakan di:
--    - Field level (calculation, validation)
--    - Workflow level (transition conditions, actions)
--    - Form level (on submit, on update)
--
-- 4. Custom formula menggunakan expression engine yang aman
--    Contoh: "{salary} * {tax_rate} - {deduction}"
-- =====================================================
