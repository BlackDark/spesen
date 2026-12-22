import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import {
  getGetEmployerQueryOptions,
  getSaveEmployerMutationOptions,
  getUpdateMeMutationOptions,
} from "@/api/gen/api";
import type { ProfileInput } from "@/api/gen/model";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Skeleton } from "@/components/ui/skeleton";
import { Textarea } from "@/components/ui/textarea";
import { invalidate } from "@/lib/api";
import { sessionQuery, useUser } from "@/lib/session";
import { applyTheme, type Theme } from "@/lib/theme";
import { m } from "@/paraglide/messages";
import { getLocale, setLocale } from "@/paraglide/runtime";

export function EmployerCard() {
  const qc = useQueryClient();
  const { data: wrapper, isLoading } = useQuery(getGetEmployerQueryOptions());
  const data = wrapper?.employer;
  const save = useMutation({
    ...getSaveEmployerMutationOptions(),
    onSuccess: (e) => {
      qc.setQueryData(getGetEmployerQueryOptions().queryKey, { employer: e });
      invalidate("getDashboard");
      toast.success(m.saved());
    },
  });
  if (isLoading) return <Skeleton className="h-48" />;
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.employer()}</CardTitle>
        <CardDescription>{m.employer_hint()}</CardDescription>
      </CardHeader>
      <CardContent>
        <form
          key={data?.version ?? 0}
          className="grid gap-4 sm:grid-cols-2"
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            save.mutate({
              data: {
                name: String(f.get("name")),
                address: String(f.get("address")),
                version: data?.version,
              },
            });
          }}
        >
          <FormField label={m.employer_name()} htmlFor="emp-name">
            <Input id="emp-name" name="name" defaultValue={data?.name} required />
          </FormField>
          <FormField label={m.address()} htmlFor="emp-address">
            <Textarea id="emp-address" name="address" defaultValue={data?.address} rows={2} />
          </FormField>
          <div className="sm:col-span-2">
            <Button type="submit" disabled={save.isPending}>
              {m.save()}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}

export function ProfileCard() {
  const user = useUser();
  const qc = useQueryClient();
  const [p, setP] = useState<ProfileInput>({
    name: user.name,
    email: user.email,
    locale: user.locale as ProfileInput["locale"],
    theme: user.theme as ProfileInput["theme"],
    employeeNumber: user.employeeNumber,
    address: user.address,
    iban: user.iban,
  });
  const save = useMutation({
    ...getUpdateMeMutationOptions(),
    onSuccess: (u) => {
      qc.setQueryData(sessionQuery.queryKey, (s) => (s ? { ...s, user: u } : s));
      applyTheme(u.theme as Theme);
      toast.success(m.saved());
      if (u.locale !== getLocale()) setLocale(u.locale as "de" | "en");
    },
  });
  const set =
    (k: keyof ProfileInput) =>
    (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) =>
      setP({ ...p, [k]: e.target.value });
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.profile()}</CardTitle>
        <CardDescription>{m.profile_hint()}</CardDescription>
      </CardHeader>
      <CardContent>
        <form
          className="grid gap-4 sm:grid-cols-2"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate({ data: p });
          }}
        >
          <FormField label={m.your_name()} htmlFor="name">
            <Input id="name" value={p.name} onChange={set("name")} required autoComplete="name" />
          </FormField>
          <FormField label={m.email()} htmlFor="email">
            <Input
              id="email"
              type="email"
              value={p.email ?? ""}
              onChange={set("email")}
              autoComplete="email"
            />
          </FormField>
          <FormField label={m.employee_number()} htmlFor="empno">
            <Input id="empno" value={p.employeeNumber ?? ""} onChange={set("employeeNumber")} />
          </FormField>
          <FormField label={m.iban()} htmlFor="iban" hint={m.iban_hint()}>
            <Input id="iban" value={p.iban ?? ""} onChange={set("iban")} autoComplete="off" />
          </FormField>
          <FormField label={m.address()} htmlFor="address" className="sm:col-span-2">
            <Textarea id="address" value={p.address ?? ""} onChange={set("address")} rows={2} />
          </FormField>
          <FormField label={m.language()} htmlFor="locale">
            <NativeSelect id="locale" value={p.locale} onChange={set("locale")}>
              <option value="de">Deutsch</option>
              <option value="en">English</option>
            </NativeSelect>
          </FormField>
          <FormField label={m.theme()} htmlFor="theme">
            <NativeSelect id="theme" value={p.theme} onChange={set("theme")}>
              <option value="dark">{m.theme_dark()}</option>
              <option value="light">{m.theme_light()}</option>
              <option value="system">{m.theme_system()}</option>
            </NativeSelect>
          </FormField>
          <div className="sm:col-span-2">
            <Button type="submit" disabled={save.isPending}>
              {m.save()}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
