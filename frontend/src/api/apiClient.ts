import createClient from 'openapi-fetch'

import type { paths } from '@/api/schema'

export const roomDeletedCloseCode = 4004

export const apiClient = createClient<paths>()
