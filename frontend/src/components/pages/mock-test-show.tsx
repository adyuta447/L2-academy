import { MockTestSession } from "@/components/organisms/mock-test-session";
import { AppPage } from "@/components/templates/app-page";
import type { MockTest } from "@/types/mock-test";

export default function MockTestShow(test: MockTest) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <MockTestSession key={test.id} test={test} />
        </AppPage>
    );
}
