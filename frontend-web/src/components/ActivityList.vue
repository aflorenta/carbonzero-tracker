<script setup lang="ts">
import { onMounted } from 'vue'
import { useActivityStore } from '../stores/activity'

const store = useActivityStore()

onMounted(() => {
  store.fetchActivities('user-1')
})

const getIcon = (type: string) => {
  switch(type) {
    case 'car_travel': return '🚗'
    case 'flight': return '✈️'
    case 'public_transport': return '🚌'
    case 'boat': return '🚢'
    case 'bike': return '🚲'
    default: return '🌿'
  }
}

const formatType = (type: string) => {
  switch (type) {
    case 'car_travel': return 'Voiture'
    case 'flight': return 'Avion'
    case 'public_transport': return 'Transports en commun'
    case 'boat': return 'Bateau'
    case 'bike': return 'Vélo'
    default: return type
  }
}
</script>

<template>
  <div class="list-container">
    <div class="list-header">
      <h3>Activités récentes</h3>
      <span class="badge" v-if="store.activities.length > 0">{{ Math.min(store.activities.length, 4) }}</span>
    </div>
    
    <div v-if="store.loading && store.activities.length === 0" class="loading-state glass-panel">
      <div class="spinner-dark"></div>
      <p>Chargement de votre impact...</p>
    </div>
    
    <div v-else-if="store.activities.length === 0" class="empty-state glass-panel">
      <div class="empty-icon">🌱</div>
      <h4>Aucune activité</h4>
      <p>Enregistrez votre premier trajet pour voir votre empreinte carbone.</p>
    </div>
    
    <ul v-else class="activity-list">
      <li v-for="activity in store.activities.slice(0, 4)" :key="activity.id" class="activity-card glass-panel">
        <div class="card-icon">{{ getIcon(activity.type) }}</div>
        
        <div class="card-content">
          <div class="card-title">{{ formatType(activity.type) }}</div>
          <div class="card-date">{{ new Date(activity.timestamp).toLocaleDateString() }}</div>
        </div>
        
        <div class="card-stats">
          <div class="stat-distance">{{ activity.distance }} km</div>
          <div class="stat-co2">{{ activity.co2_emissions.toFixed(2) }} kg CO₂</div>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.list-container {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.list-header {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 0.5rem;
}

.list-header h3 {
  font-size: 1.4rem;
}

.badge {
  background: var(--accent-color);
  color: white;
  padding: 0.2rem 0.6rem;
  border-radius: 20px;
  font-size: 0.85rem;
  font-weight: 600;
}

.loading-state, .empty-state {
  padding: 3rem 2rem;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1rem;
}

.empty-icon {
  font-size: 3rem;
  opacity: 0.8;
}

.empty-state h4 {
  font-size: 1.2rem;
  margin-bottom: 0.25rem;
}

.empty-state p, .loading-state p {
  color: var(--text-secondary);
}

.spinner-dark {
  width: 30px;
  height: 30px;
  border: 3px solid rgba(16, 185, 129, 0.2);
  border-radius: 50%;
  border-top-color: var(--accent-color);
  animation: spin 1s ease-in-out infinite;
}

.activity-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.activity-card {
  display: flex;
  align-items: center;
  padding: 1.25rem;
  gap: 1.25rem;
  transition: var(--transition);
}

.activity-card:hover {
  transform: translateX(4px);
  border-color: rgba(16, 185, 129, 0.4);
}

.card-icon {
  font-size: 2rem;
  background: rgba(255, 255, 255, 0.5);
  width: 50px;
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-md);
}

.card-content {
  flex: 1;
}

.card-title {
  font-weight: 600;
  font-size: 1.05rem;
  color: var(--text-primary);
}

.card-date {
  font-size: 0.85rem;
  color: var(--text-secondary);
  margin-top: 0.2rem;
}

.card-stats {
  text-align: right;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.stat-co2 {
  font-weight: 700;
  color: var(--accent-color);
  font-size: 1.1rem;
}

.stat-distance {
  font-size: 0.9rem;
  color: var(--text-secondary);
  font-weight: 500;
}
</style>
