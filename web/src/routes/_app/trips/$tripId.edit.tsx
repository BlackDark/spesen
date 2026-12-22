import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { toast } from "sonner";
import { getGetTripQueryOptions, getUpdateTripMutationOptions } from "@/api/gen/api";
import { BackLink, PageHeader } from "@/components/common";
import { TripForm } from "@/components/trip-form";
import { Skeleton } from "@/components/ui/skeleton";
import { invalidate } from "@/lib/api";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/trips/$tripId/edit")({ component: EditTrip });

function EditTrip() {
  const { tripId } = Route.useParams();
  const id = Number(tripId);
  const qc = useQueryClient();
  const navigate = useNavigate();
  const { data } = useQuery(getGetTripQueryOptions(id));
  const update = useMutation({
    ...getUpdateTripMutationOptions(),
    onSuccess: (d) => {
      qc.setQueryData(getGetTripQueryOptions(id).queryKey, d);
      invalidate("listTrips");
      toast.success(m.trip_saved());
      navigate({ to: "/trips/$tripId", params: { tripId } });
    },
  });
  return (
    <>
      <PageHeader
        title={m.edit_trip()}
        back={
          <BackLink to="/trips/$tripId" params={{ tripId }}>
            {data?.trip.purpose ?? m.nav_trips()}
          </BackLink>
        }
      />
      {data ? (
        <TripForm
          initial={data.trip}
          version={data.trip.version}
          submitLabel={m.save_changes()}
          pending={update.isPending}
          onSubmit={(body) => update.mutate({ id, data: body })}
        />
      ) : (
        <Skeleton className="h-96" />
      )}
    </>
  );
}
