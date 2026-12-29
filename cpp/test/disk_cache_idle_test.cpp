#include <gtest/gtest.h>
#include "test/test_shared.h"
#include "devices/disk_cache.h"
#include <fstream>

TEST(DiskCacheIdle, WriteBackAndRetry)
{
	const auto file = CreateTempFile(2 * 1024 * 1024);
	DiskCache cache(file.string(), 9, 4096);
	array<uint8_t, 512> buf{};
	buf[0] = 42;
	const auto start = DiskCache::Clock::now();
	ASSERT_TRUE(cache.WriteSector(buf, 0));
	buf[0] = 73;
	ASSERT_TRUE(cache.WriteSector(buf, 4095));
	ASSERT_TRUE(cache.SaveIfIdle(start + chrono::milliseconds(1999)));
	EXPECT_EQ(0, ifstream(file).get());
	const auto old_deadline = DiskCache::Clock::now() + chrono::seconds(2);
	ASSERT_TRUE(cache.ReadSector(buf, 0));
	EXPECT_EQ(42, buf[0]);
	ASSERT_TRUE(cache.SaveIfIdle(old_deadline - chrono::microseconds(1)));
	EXPECT_EQ(0, ifstream(file).get());
	ASSERT_TRUE(cache.SaveIfIdle(DiskCache::Clock::now() + chrono::seconds(2)));
	EXPECT_EQ(42, ifstream(file).get());
	EXPECT_EQ(73, ifstream(file).seekg(4095 * 512).get());

	buf[0] = 81;
	ASSERT_TRUE(cache.WriteSector(buf, 0));
	const auto moved = file.string() + ".offline";
	filesystem::rename(file, moved);
	EXPECT_FALSE(cache.Save());
	filesystem::rename(moved, file);
	ASSERT_TRUE(cache.Save());
	EXPECT_EQ(81, ifstream(file).get());
	filesystem::remove(file);
}
