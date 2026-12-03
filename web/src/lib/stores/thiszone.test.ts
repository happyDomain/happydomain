import { describe, it, expect, beforeEach, vitest } from 'vitest';
import { get } from 'svelte/store';

import { thisZone, thisZoneError, thisAliases, sortedDomains, sortedDomainsWithIntermediate, getZone, showZone } from './thiszone';
import { NotAuthorizedError } from '$lib/hey-api';
import type { Domain } from '$lib/model/domain';
import { ServiceCombined } from '$lib/model/service.svelte';
import { createMockResponse } from '$lib/test-utils/api-mocks';
import { makeZone } from '$lib/test-utils/fixtures';

describe('Zone Store', () => {
  beforeEach(() => {
    thisZone.set(null); // Réinitialiser le store avant chaque test
  });

  it('should initialize thisZone as null', () => {
    expect(get(thisZone)).toBeNull();
  });

  it('should compute aliases correctly', () => {
    const zone = makeZone({
      services: {
        'example.com': [new ServiceCombined({ _svctype: 'svcs.Alias', _domain: 'example.com', Service: { record: { Hdr: { Rrtype: 5 }, Target: 'target.com' } } })],
      },
    });
    thisZone.set(zone);
    expect(get(thisAliases)).toEqual({ 'target.com': ['example.com'] });
  });

  it('should return sorted domains', () => {
    const zone = makeZone({
      services: {
        'b.example.com': [],
        'a.example.com': [],
      },
    });
    thisZone.set(zone);
    expect(get(sortedDomains)).toEqual(['a.example.com', 'b.example.com']);
  });

  it('should return sorted domains with intermediate', () => {
    const zone = makeZone({
      services: {
        'a.b.example.com': [],
        'b.example.com': [],
      },
    });
    thisZone.set(zone);
    const result = get(sortedDomainsWithIntermediate);
    expect(result).toContain('b.example.com');
    expect(result).toContain('a.b.example.com');
  });

  it('should retrieve and set a zone', async () => {
    const domain: Domain = {
      id: 'domain-123',
      id_owner: 'owner-123',
      id_provider: 'provider-123',
      domain: 'example.com',
      group: 'default',
      zone_history: ['123'],
    };
    const zoneId = '123';
    const mockZone = { id: zoneId, name: 'example.com', last_modified: '2024-01-01T00:00:00Z', services: {} };

    // Mock de l'API with proper Response object
    globalThis.fetch = vitest.fn(() =>
      Promise.resolve(createMockResponse(mockZone))
    ) as any;

    const zone = await getZone(domain, zoneId);
    const expectedZone = { id: zoneId, name: 'example.com', last_modified: new Date('2024-01-01T00:00:00Z'), services: {} };
    expect(zone).toEqual(expectedZone);
    expect(get(thisZone)).toEqual(expectedZone);
  });

  describe('showZone', () => {
    const domain: Domain = {
      id: 'domain-123',
      id_owner: 'owner-123',
      id_provider: 'provider-123',
      domain: 'example.com',
      group: 'default',
      zone_history: ['123'],
    };

    beforeEach(() => {
      thisZoneError.set(null);
    });

    it('keeps the failure for the page to show', async () => {
      globalThis.fetch = vitest.fn(() =>
        Promise.reject(new TypeError('NetworkError when attempting to fetch resource.'))
      ) as any;

      await showZone(domain, '123');

      expect(get(thisZone)).toBeNull();
      expect(get(thisZoneError)?.zoneId).toBe('123');
      expect(get(thisZoneError)?.error.message).toBe('NetworkError when attempting to fetch resource.');
    });

    it('forgets the failure once the zone loads', async () => {
      thisZoneError.set({ zoneId: '123', error: new Error('earlier') });
      globalThis.fetch = vitest.fn(() =>
        Promise.resolve(createMockResponse({ id: '123', services: {} }))
      ) as any;

      await showZone(domain, '123');

      expect(get(thisZoneError)).toBeNull();
      expect(get(thisZone)?.id).toBe('123');
    });

    it('leaves a lost session to the whole app', async () => {
      globalThis.fetch = vitest.fn(() =>
        Promise.reject(new NotAuthorizedError('Not authenticated'))
      ) as any;

      await expect(showZone(domain, '123')).rejects.toBeInstanceOf(NotAuthorizedError);
      expect(get(thisZoneError)).toBeNull();
    });

    it('keeps the failure of a zone reloaded in place', async () => {
      globalThis.fetch = vitest.fn(() =>
        Promise.reject(new TypeError('NetworkError when attempting to fetch resource.'))
      ) as any;

      await expect(getZone(domain, '123')).resolves.toBeUndefined();

      expect(get(thisZone)).toBeNull();
      expect(get(thisZoneError)?.zoneId).toBe('123');
    });

    it('drops a late failure of a zone no longer asked for', async () => {
      let failOld: (e: Error) => void = () => {};
      globalThis.fetch = vitest
        .fn()
        .mockImplementationOnce(() => new Promise((_, reject) => (failOld = reject)))
        .mockImplementationOnce(() => Promise.reject(new TypeError('offline'))) as any;

      const old = showZone(domain, 'old');
      await showZone(domain, 'new');
      failOld(new TypeError('late'));
      await old;

      expect(get(thisZoneError)?.zoneId).toBe('new');
    });

    it('drops a late zone no longer asked for', async () => {
      let answerOld: (r: Response) => void = () => {};
      globalThis.fetch = vitest
        .fn()
        .mockImplementationOnce(() => new Promise((resolve) => (answerOld = resolve)))
        .mockImplementationOnce(() => Promise.reject(new TypeError('offline'))) as any;

      const old = showZone(domain, 'old');
      await showZone(domain, 'new');
      answerOld(createMockResponse({ id: 'old', services: {} }));
      await old;

      expect(get(thisZone)).toBeNull();
      expect(get(thisZoneError)?.zoneId).toBe('new');
    });
  });
});
