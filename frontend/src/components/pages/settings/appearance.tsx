'use client';

import AppearanceTabs from '@/components/appearance-tabs';
import Heading from '@/components/heading';
import { editAppearance } from '@/routes';

export default function Appearance() {
    return (
        <>

            <h1 className="sr-only">Appearance settings</h1>

            <div className="space-y-6">
                <Heading
                    variant="small"
                    title="Appearance settings"
                    description="Update the appearance settings for your account"
                />
                <AppearanceTabs />
            </div>
        </>
    );
}

