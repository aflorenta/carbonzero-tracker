/**
 * @vitest-environment jsdom
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import ActivityForm from '../ActivityForm.vue'

// Mock the store module
vi.mock('../../stores/activity', () => ({
    useActivityStore: vi.fn(() => ({
        recordActivity: vi.fn(),
        loading: false,
        error: null
    }))
}))

describe('ActivityForm', () => {
    it('renders correctly', () => {
        const wrapper = mount(ActivityForm)
        expect(wrapper.find('form').exists()).toBe(true)
        expect(wrapper.find('button[type="submit"]').text()).toBe('Record Activity')
    })
})
