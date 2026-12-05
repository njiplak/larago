import { Link, usePage } from '@inertiajs/react';
import { cn } from 'cn';
import { ArrowLeftIcon, ArrowRightIcon } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button } from '@/components/ui/button';

const testimonials = [
    {
        quote: 'We moved our backend from Laravel to Go without giving up the conventions we loved. Our first feature shipped in a week, and the whole team still knows where everything lives.',
        name: 'Maya Chen',
        role: 'Engineering Lead',
        company: 'Northwind Studio',
    },
    {
        quote: 'Migrations, queues and Inertia pages in a single Go binary. Deploys went from a checklist to one command, and our servers barely notice the traffic.',
        name: 'Daniel Okafor',
        role: 'Founder',
        company: 'Brightline Labs',
    },
    {
        quote: 'I came for the speed of Go and stayed for the routing and validation. Anyone who has written Laravel feels at home on day one.',
        name: 'Sofia Rossi',
        role: 'Senior Developer',
        company: 'Atlas Commerce',
    },
];

export function AuthShowcase() {
    const { name } = usePage().props;
    const [slide, setSlide] = useState({ index: 0, direction: 1 });

    function step(direction: 1 | -1) {
        setSlide(({ index }) => ({
            index: (index + direction + testimonials.length) % testimonials.length,
            direction,
        }));
    }

    return (
        <aside className="relative hidden flex-col justify-between bg-muted bg-[url(/images/auth-showcase.jpg)] bg-cover bg-center p-8 text-white lg:flex xl:p-10">
            <div className="pointer-events-none absolute inset-0 bg-linear-to-b from-black/40 via-transparent to-black/40" />
            <Link href="/" className="relative flex items-center gap-2 self-start font-medium">
                <span className="flex size-8 items-center justify-center rounded-lg bg-white text-sm font-semibold text-black">
                    {name.charAt(0)}
                </span>
                {name}
            </Link>
            <div className="relative overflow-hidden rounded-2xl bg-white/10 p-8 shadow-lg ring-1 ring-white/20 backdrop-blur-lg">
                {/* Every slide shares one grid cell, so the card is always as tall as the longest quote. */}
                <div className="grid" aria-live="polite">
                    {testimonials.map((testimonial, index) => (
                        <div
                            key={testimonial.name}
                            className={cn(
                                'col-start-1 row-start-1',
                                index === slide.index
                                    ? 'duration-300 ease-out-quint animate-in blur-in-2 fade-in'
                                    : 'invisible',
                                index === slide.index &&
                                    (slide.direction === 1
                                        ? 'motion-safe:slide-in-from-right-3'
                                        : 'motion-safe:slide-in-from-left-3'),
                            )}
                        >
                            <blockquote className="text-xl leading-relaxed text-balance">
                                &ldquo;{testimonial.quote}&rdquo;
                            </blockquote>
                            <p className="mt-8 text-2xl font-semibold">{testimonial.name}</p>
                            <p className="mt-4 font-medium">{testimonial.role}</p>
                            <p className="text-sm text-white/80">{testimonial.company}</p>
                        </div>
                    ))}
                </div>
                <div className="absolute right-6 bottom-6 flex gap-1">
                    <ArrowButton label="Previous testimonial" onClick={() => step(-1)}>
                        <ArrowLeftIcon />
                    </ArrowButton>
                    <ArrowButton label="Next testimonial" onClick={() => step(1)}>
                        <ArrowRightIcon />
                    </ArrowButton>
                </div>
            </div>
        </aside>
    );
}

function ArrowButton({ label, onClick, children }: { label: string; onClick: () => void; children: ReactNode }) {
    return (
        <Button
            variant="ghost"
            size="icon"
            aria-label={label}
            onClick={onClick}
            className="rounded-full text-white hover:bg-white/15 hover:text-white active:scale-[0.97] dark:hover:bg-white/15"
        >
            {children}
        </Button>
    );
}
