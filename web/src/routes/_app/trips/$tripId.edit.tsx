import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { toast } from "sonner";
import { getTripOptions, updateTripMutation } from "@/api/gen/@tanstack/react-query.gen";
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
  const { data } = useQuery(getTripOptions({ path: { id } }));
  const update = useMutation({
    ...updateTripMutation(),
    onSuccess: (d) => {
      qc.setQueryData(getTripOptions({ path: { id } }).queryKey, d);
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
          onSubmit={(body) => update.mutate({ path: { id }, body })}
        />
      ) : (
        <Skeleton className="h-96" />
      )}
    </>
  );
}
