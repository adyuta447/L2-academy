export const api = {
    health: "/api/health",
    auth: {
        me: "/api/auth/me",
        login: "/api/auth/login",
        register: "/api/auth/register",
        logout: "/api/auth/logout",
        forgotPassword: "/api/auth/forgot-password",
        resetPassword: "/api/auth/reset-password",
        confirmPassword: "/api/auth/confirm-password",
        verificationNotification: "/api/auth/email/verification-notification",
    },
    dashboard: "/api/dashboard",
    notifications: {
        index: "/api/notifications",
        readAll: "/api/notifications/read",
    },
    learn: {
        index: (level?: string) =>
            level
                ? `/api/learn?level=${encodeURIComponent(level)}`
                : "/api/learn",
        show: (lessonId: number | string) => `/api/learn/${lessonId}`,
        quiz: (lessonId: number | string) => `/api/learn/${lessonId}/quiz`,
        answer: (lessonId: number | string, questionId: number | string) =>
            `/api/learn/${lessonId}/quiz/${questionId}`,
        progress: (lessonId: number | string) =>
            `/api/learn/${lessonId}/progress`,
    },
    preTest: {
        show: "/api/pretest",
        submit: "/api/pretest/attempts",
    },
    practice: {
        index: "/api/practice",
        show: (setId: number | string) => `/api/practice/${setId}`,
        submit: (setId: number | string) => `/api/practice/${setId}/attempts`,
        export: (setId: number | string) => `/api/practice/${setId}/export`,
    },
    mockTests: {
        index: "/api/mock-tests",
        show: (testId: number | string) => `/api/mock-tests/${testId}`,
        submit: (testId: number | string) => `/api/mock-tests/${testId}/submit`,
    },
    profile: {
        show: "/api/profile",
        update: "/api/profile",
        destroy: "/api/profile",
        avatar: "/api/profile/avatar",
    },
    settings: {
        security: "/api/settings/security",
        password: "/api/settings/password",
    },
    tryouts: {
        index: "/api/tryouts",
        history: "/api/tryouts/history",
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
        summary: "/api/admin/summary",
        materials: "/api/admin/materials",
        material: (materialId: number | string) =>
            `/api/admin/materials/${materialId}`,
        materialQuiz: (materialId: number | string) =>
            `/api/admin/materials/${materialId}/quiz`,
        materialVideo: (materialId: number | string, seconds: number) =>
            `/uploads/admin/materials/${materialId}/video?duration_seconds=${seconds}`,
        practiceSets: "/api/admin/practice-sets",
        practiceSet: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}`,
        practiceQuestions: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}/questions`,
        practiceAudio: (setId: number | string) =>
            `/uploads/admin/practice-sets/${setId}/audio`,
        practiceDuplicate: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}/duplicate`,
        mockTests: "/api/admin/mock-tests",
        mockTest: (testId: number | string) =>
            `/api/admin/mock-tests/${testId}`,
        defaults: "/api/admin/defaults",
        tryouts: "/api/admin/tryouts",
        tryout: (id: number | string) => `/api/admin/tryouts/${id}`,
        subtests: (tryoutId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/subtests`,
        subtest: (tryoutId: number | string, subtestId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}`,
        questions: (tryoutId: number | string, subtestId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}/questions`,
        question: (
            tryoutId: number | string,
            subtestId: number | string,
            questionId: number | string,
        ) =>
            `/api/admin/tryouts/${tryoutId}/subtests/${subtestId}/questions/${questionId}`,
    },
} as const;
