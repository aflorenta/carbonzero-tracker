<script setup lang="ts">
import { ref, computed } from 'vue'
import { useActivityStore } from '../stores/activity'

const store = useActivityStore()
const type = ref('car_travel')
const distance = ref(0)
const userId = ref('user-1') // Hardcoded for demo

const estimatedCo2 = computed(() => {
  const dist = distance.value || 0
  switch (type.value) {
    case 'car_travel': return (dist * 0.12).toFixed(2)
    case 'flight': return (dist * 0.25).toFixed(2)
    case 'public_transport': return (dist * 0.04).toFixed(2)
    case 'boat': return (dist * 0.25).toFixed(2)
    case 'bike': return '0.00'
    default: return '0.00'
  }
})

async function handleSubmit() {
  if (distance.value <= 0) return
  await store.recordActivity({
    user_id: userId.value,
    type: type.value,
    distance: distance.value
  })
  // Reset form
  distance.value = 0
}
</script>

<template>
  <div class="form-card glass-panel">
    <h3>Nouvelle activité</h3>
    <p class="subtitle">Entrez les détails de votre trajet ci-dessous</p>
    
    <form @submit.prevent="handleSubmit">      
      
      <div class="form-group">
        <label>Moyen de transport</label>
        <select v-model="type" class="input-field">
          <option value="car_travel">🚗 Voiture</option>
          <option value="flight">✈️ Avion</option>
          <option value="public_transport">🚌 Transports en commun</option>
          <option value="boat">🚢 Bateau (Paquebot)</option>
          <option value="bike">🚲 Vélo</option>
        </select>
      </div>
      
      <div class="form-group">
        <label>Distance (km)</label>
        <input v-model.number="distance" type="number" min="0" step="0.1" class="input-field" placeholder="ex. 15.5"/>
      </div>

      <div class="estimation-box">
        <span class="estimation-label">Impact estimé :</span>
        <span class="estimation-value">{{ estimatedCo2 }} kg CO₂</span>
      </div>
      
      <button type="submit" :disabled="store.loading" class="btn-primary">
        <span v-if="store.loading" class="spinner"></span>
        <span v-else>🌍 Enregistrer l'activité</span>
      </button>
      
      <p v-if="store.error" class="error-msg">⚠️ {{ store.error }}</p>
    </form>
  </div>
</template>

<style scoped>
.form-card {
  padding: 2rem;
}

.form-card h3 {
  font-size: 1.4rem;
  margin-bottom: 0.25rem;
}

.subtitle {
  color: var(--text-secondary);
  font-size: 0.9rem;
  margin-bottom: 1.5rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  font-weight: 500;
  font-size: 0.95rem;
  color: var(--text-primary);
}

.btn-primary {
  width: 100%;
  margin-top: 1rem;
}

.btn-primary:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.error-msg {
  color: var(--danger-color);
  margin-top: 1rem;
  font-size: 0.9rem;
  text-align: center;
  font-weight: 500;
  padding: 0.5rem;
  background: rgba(239, 68, 68, 0.1);
  border-radius: var(--radius-md);
}

.spinner {
  width: 20px;
  height: 20px;
  border: 3px solid rgba(255,255,255,0.3);
  border-radius: 50%;
  border-top-color: white;
  animation: spin 1s ease-in-out infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.estimation-box {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: rgba(16, 185, 129, 0.1);
  border-radius: var(--radius-md);
  margin-bottom: 1rem;
}

.estimation-label {
  font-weight: 500;
  color: var(--text-primary);
}

.estimation-value {
  font-weight: 700;
  font-size: 1.2rem;
  color: var(--accent-color);
}
</style>
