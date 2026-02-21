import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface Activity {
    id: string
    user_id: string
    type: string
    distance: number
    co2_emissions: number
    timestamp: string
}

export const useActivityStore = defineStore('activity', () => {
    const activities = ref<Activity[]>([])
    const loading = ref(false)
    const error = ref<string | null>(null)

    async function fetchActivities(userId: string) {
        loading.value = true
        error.value = null
        try {
            const response = await fetch(`/api/v1/activities?user_id=${userId}`)
            if (!response.ok) throw new Error('Impossible de récupérer les activités')
            const data = await response.json()
            if (data == null) {
                activities.value = []
            } else {
                activities.value = data
            }
        } catch (e: any) {
            error.value = e.message
        } finally {
            loading.value = false
        }
    }

    async function recordActivity(data: { user_id: string; type: string; distance: number }) {
        loading.value = true
        error.value = null
        try {
            const response = await fetch('/api/v1/activities', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(data),
            })
            if (!response.ok) throw new Error("Échec de l'enregistrement de l'activité. Veuillez réessayer.")
            // Refresh list
            await fetchActivities(data.user_id)
        } catch (e: any) {
            error.value = e.message
        } finally {
            loading.value = false
        }
    }

    return { activities, loading, error, fetchActivities, recordActivity }
})
