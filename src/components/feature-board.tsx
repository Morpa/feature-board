"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { featureSchema, type Feature, type FeatureInput } from "@/lib/features";
import { createFeature, voteFeature } from "@/app/actions";

export default function FeatureBoard({ features }: { features: Feature[] }) {
  const [pending, startTransition] = useTransition();
  const {
    register,
    handleSubmit,
    reset,
    setError,
    clearErrors,
    formState: { errors, isSubmitting },
  } = useForm<FeatureInput>({
    resolver: zodResolver(featureSchema),
    defaultValues: { title: "", description: "" },
  });

  const submit = handleSubmit(async (values) => {
    clearErrors("root");
    try {
      const result = await createFeature(values);
      if (result.error) setError("root", { message: result.error });
      else reset();
    } catch {
      setError("root", { message: "Request failed" });
    }
  });

  function vote(id: number) {
    clearErrors("root");
    startTransition(async () => {
      try {
        const result = await voteFeature(id);
        if (result.error) setError("root", { message: result.error });
      } catch {
        setError("root", { message: "Request failed" });
      }
    });
  }

  return (
    <main className="min-h-screen bg-slate-950 text-white p-6">
      <div className="mx-auto max-w-2xl space-y-6">
        <header>
          <p className="text-cyan-400">FeatureBoard</p>
          <h1 className="text-3xl font-bold">Help shape our product.</h1>
        </header>
        <form
          onSubmit={submit}
          className="grid gap-3 rounded-xl border border-slate-700 p-5"
        >
          <input
            {...register("title")}
            aria-label="Feature title"
            placeholder="Feature title"
            className="rounded bg-slate-800 p-3"
          />
          {errors.title && <p role="alert">{errors.title.message}</p>}
          <textarea
            {...register("description")}
            aria-label="Description"
            placeholder="Describe your idea"
            className="rounded bg-slate-800 p-3"
          />
          {errors.description && (
            <p role="alert">{errors.description.message}</p>
          )}
          <button
            disabled={isSubmitting || pending}
            className="rounded bg-cyan-400 p-3 font-semibold text-slate-950"
          >
            Submit feature
          </button>
        </form>
        {errors.root && (
          <p role="alert" className="text-red-400">
            {errors.root.message}
          </p>
        )}
        <h2 className="text-xl font-semibold">Most voted</h2>
        {features.map((f) => (
          <article
            key={f.id}
            className="flex gap-4 rounded-xl border border-slate-700 p-4"
          >
            <button
              disabled={pending || isSubmitting}
              onClick={() => vote(f.id)}
              aria-label={`Upvote ${f.title}`}
              className="min-w-14 rounded-lg bg-slate-800 p-2"
            >
              ▲<br />
              {f.votes}
            </button>
            <div>
              <h3 className="font-semibold">{f.title}</h3>
              <p className="text-slate-400">{f.description}</p>
            </div>
          </article>
        ))}
      </div>
    </main>
  );
}
