import 'react';

declare module 'react' {
    interface InputHTMLAttributes<T> {
        passwordrules?: string;
    }
}

declare module '*.svg' {
    const markup: string;
    export default markup;
}
