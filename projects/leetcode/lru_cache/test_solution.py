import unittest

from projects.leetcode.lru_cache.solution import LRUCache


class TestLRUCache(unittest.TestCase):
    def test_basic_usage(self):
        cache = LRUCache(2)
        cache.put(1, 1)
        cache.put(2, 2)
        self.assertEqual(cache.get(1), 1)
        cache.put(3, 3)
        self.assertEqual(cache.get(2), -1)  # evicted
        cache.put(4, 4)
        self.assertEqual(cache.get(1), -1)  # evicted
        self.assertEqual(cache.get(3), 3)
        self.assertEqual(cache.get(4), 4)

    def test_update_existing_key(self):
        cache = LRUCache(2)
        cache.put(1, 10)
        cache.put(1, 20)
        self.assertEqual(cache.get(1), 20)
        cache.put(2, 30)
        cache.put(3, 40)
        self.assertEqual(cache.get(1), -1)  # evicted (it was least recently used)
        self.assertEqual(cache.get(2), 30)
        self.assertEqual(cache.get(3), 40)

    def test_capacity_one(self):
        cache = LRUCache(1)
        cache.put(1, 1)
        self.assertEqual(cache.get(1), 1)
        cache.put(2, 2)
        self.assertEqual(cache.get(1), -1)
        self.assertEqual(cache.get(2), 2)

    def test_repeated_access_keeps_recent(self):
        cache = LRUCache(2)
        cache.put(1, 1)
        cache.put(2, 2)
        cache.get(1)
        cache.put(3, 3)
        self.assertEqual(cache.get(1), 1)  # still in cache
        self.assertEqual(cache.get(2), -1)
        self.assertEqual(cache.get(3), 3)

    def test_empty_cache_get_returns_minus_one(self):
        cache = LRUCache(2)
        self.assertEqual(cache.get(5), -1)

    def test_stress(self):
        cache = LRUCache(50)
        for i in range(50):
            cache.put(i, i * 10)
        for i in range(25):
            cache.get(i)
        for i in range(50, 75):
            cache.put(i, i * 10)
        for i in range(25):
            self.assertEqual(cache.get(i), i * 10)
