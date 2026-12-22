import { useMutation } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { toast } from "sonner";
import { getCreateTripMutationOptions } from "@/api/gen/api";
import { BackLink, PageHeader } from "@/components/common";
import { TripForm } from "@/components/trip-form";
import { invalidate } from "@/lib/api";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/trips/new")({ component: NewTrip });

function NewTrip() {
  const navigate = useNavigate();
  const create = useMutation({
    ...getCreateTripMutationOptions(),
    onSuccess: (d) => {
      invalidate("listTrips");
      toast.success(m.trip_saved());
      navigate({ to: "/trips/$tripId", params: { tripId: String(d.trip.id) } });
    },
  });
  return (
    <>
      <PageHeader title={m.new_trip()} back={<BackLink to="/trips">{m.nav_trips()}</BackLink>} />
      <TripForm
        submitLabel={m.save_trip()}
        pending={create.isPending}
        onSubmit={(body) => create.mutate({ data: body })}
      />
    </>
  );
}
