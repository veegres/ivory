import {AutocompleteUuid, Option} from "../../../shared/component/autocomplete/AutocompleteUuid"
import {getShortUuid, VaultOptions} from "../../../shared/helper/HelperUtils"
import {useRouterVault} from "../../vault/api/VaultHook"
import {VaultType} from "../../vault/api/VaultType"

type Props = {
    type: VaultType[],
    label?: string,
    selected?: string,
    username?: string,
    onUpdate: (type: VaultType, s?: string) => void,
    error?: boolean,
}

export function ClusterOptionsVault(props: Props) {
    const {type, onUpdate, selected, username, error = false} = props
    if (type.length === 0) {
        throw new Error("ClusterOptionsVault requires at least one vault type")
    }
    const types = type
    const passId = selected ?? ""
    const label = props.label ?? VaultOptions[types[0]].label

    const query = useRouterVault(types.length === 1 ? types[0] : undefined)
    const options = Object.entries(query.data ?? {})
        .filter(([, value]) => types.includes(value.type) && (!username || value.username === username))
        .map(([key, value]) => ({
            key,
            short: getShortUuid(key),
            name: types.length > 1 ? `${value.username} (${VaultOptions[value.type].name})` : value.username
        }))

    return (
        <AutocompleteUuid
            label={label}
            selected={{key: passId, short: getShortUuid(passId)}}
            options={options}
            loading={query.isPending}
            onUpdate={handleUpdate}
            error={error}
        />
    )

    function handleUpdate(option: Option | null) {
        const selectedType = option && query.data?.[option.key]?.type
        onUpdate(selectedType ?? types[0], option?.key)
    }

}
