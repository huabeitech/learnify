import { OptionCombobox } from "@/components/option-combobox"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { admin, type Org } from "./api"

export function OrganizationFilter({
  value,
  onChange,
  revision = 0,
}: {
  value: string
  onChange: (value: string) => void
  revision?: number
}) {
  const orgs = useResource<{ items: Pick<Org, "id" | "name" | "code">[] }>(
    "organization-options?v=" + revision,
    admin
  )

  return (
    <div className="w-full sm:w-40">
      <input type="hidden" name="organizationId" value={value} />
      <OptionCombobox
        placeholder="全部组织"
        searchPlaceholder="搜索组织名称或编码"
        options={[
          { label: "全部组织", value: "" },
          ...(orgs.data?.items ?? []).map((org) => ({
            label: org.name + " · " + org.code,
            value: String(org.id),
          })),
        ]}
        value={value}
        onChange={onChange}
      />
      {orgs.error && (
        <button type="button" onClick={orgs.reload}>
          重新加载组织
        </button>
      )}
    </div>
  )
}
