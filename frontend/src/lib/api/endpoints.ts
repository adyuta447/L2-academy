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
        show: (token: string) => `/api/tryout_toefl_itp/${token}`,
        answer: (token: string) => `/api/tryout_toefl_itp/${token}/answer`,
        nextSubtest: (token: string) => `/api/tryout_toefl_itp/${token}/next-section`,
        finish: (token: string) => `/api/tryout_toefl_itp/${token}/finish`,
        events: (token: string) => `/api/tryout_toefl_itp/${token}/events`,
        export: (token: string, mode: string) => `/api/tryout_toefl_itp/${token}/export?mode=${mode}`,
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
            `/api/admin/materials/${materialId}/video?duration_seconds=${seconds}`,
        practiceSets: "/api/admin/practice-sets",
        practiceSet: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}`,
        practiceQuestions: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}/questions`,
        practiceAudio: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}/audio`,
        practiceDuplicate: (setId: number | string) =>
            `/api/admin/practice-sets/${setId}/duplicate`,
        mockTests: "/api/admin/mock-tests",
        mockTest: (testId: number | string) =>
            `/api/admin/mock-tests/${testId}`,
        defaults: "/api/admin/defaults",
        tryouts: "/api/admin/tryouts",
        tryout: (id: number | string) => `/api/admin/tryouts/${id}`,
        subtests: (tryoutId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections`,
        subtest: (tryoutId: number | string, subtestId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections/${subtestId}`,
        questions: (tryoutId: number | string, subtestId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections/${subtestId}/questions`,
        stimuli: (tryoutId: number | string, sectionId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections/${sectionId}/stimuli`,
        stimulus: (tryoutId: number | string, sectionId: number | string, stimulusId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections/${sectionId}/stimuli/${stimulusId}`,
        stimulusAudio: (tryoutId: number | string, sectionId: number | string, stimulusId: number | string) =>
            `/api/admin/tryouts/${tryoutId}/sections/${sectionId}/stimuli/${stimulusId}/audio`,
        question: (
            tryoutId: number | string,
            subtestId: number | string,
            questionId: number | string,
        ) =>
            `/api/admin/tryouts/${tryoutId}/sections/${subtestId}/questions/${questionId}`,
    },
} as const;
