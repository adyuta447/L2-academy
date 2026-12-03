export const api = {
    health: '/api/health',
    auth: {
        me: '/api/auth/me',
        login: '/api/auth/login',
        register: '/api/auth/register',
        logout: '/api/auth/logout',
        forgotPassword: '/api/auth/forgot-password',
        resetPassword: '/api/auth/reset-password',
        confirmPassword: '/api/auth/confirm-password',
        verificationNotification: '/api/auth/email/verification-notification',
    },
    dashboard: '/api/dashboard',
    notifications: {
        index: '/api/notifications',
        readAll: '/api/notifications/read',
    },
    learn: {
        index: (level?: string) => (level ? `/api/learn?level=${encodeURIComponent(level)}` : '/api/learn'),
        show: (lessonId: number | string) => `/api/learn/${lessonId}`,
        quiz: (lessonId: number | string) => `/api/learn/${lessonId}/quiz`,
    },
    practice: {
        index: (level?: string) => (level ? `/api/practice?level=${encodeURIComponent(level)}` : '/api/practice'),
        show: (setId: number | string) => `/api/practice/${setId}`,
        check: (setId: number | string) => `/api/practice/${setId}/check`,
    },
    mockTests: {
        index: '/api/mock-tests',
        show: (testId: number | string) => `/api/mock-tests/${testId}`,
        submit: (testId: number | string) => `/api/mock-tests/${testId}/submit`,
    },
    profile: {
        show: '/api/profile',
        update: '/api/profile',
        destroy: '/api/profile',
        avatar: '/api/profile/avatar',
    },
    settings: {
        security: '/api/settings/security',
        password: '/api/settings/password',
    },
    tryouts: {
        index: '/api/tryouts',
        history: '/api/tryouts/history',
        show: (code: string) => `/api/tryouts/${code}`,
        start: (code: string) => `/api/tryouts/${code}/start`,
    },
    exams: {
        show: (token: string) => `/api/exams/${token}`,
        answer: (token: string) => `/api/exams/${token}/answer`,
        nextSubtest: (token: string) => `/api/exams/${token}/next-subtest`,
        finish: (token: string) => `/api/exams/${token}/finish`,
    },
    results: (token: string) => `/api/results/${token}`,
    evaluations: (token: string) => `/api/evaluations/${token}`,
    admin: {
        defaults: '/api/admin/defaults',
        tryouts: '/api/admin/tryouts',
        tryout: (id: number | string) => `/api/admin/tryouts/${id}`,
        subtests: (tryoutId: number | string) => `/api/admin/tryouts/${tryoutId}/subtests`,
        subtest: (tryoutId: number | string, subtestId: number | string) => `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}`,
        questions: (tryoutId: number | string, subtestId: number | string) => `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}/questions`,
        question: (tryoutId: number | string, subtestId: number | string, questionId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}/questions/${questionId}`,
    },
} as const;
