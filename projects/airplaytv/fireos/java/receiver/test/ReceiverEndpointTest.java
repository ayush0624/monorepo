package com.ayush0624.airplaytv.receiver;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import org.junit.Test;

public final class ReceiverEndpointTest {
    @Test
    public void preservesStoredIdentityAcrossUpgrades() {
        assertArrayEquals(new byte[]{(byte) 0xfe, 2, 3, 4, 5, 6}, ReceiverEndpoint.address(0x0605040302ffL));
    }

    @Test
    public void addressIsAlwaysLocallyAdministeredUnicast() {
        for (int low = 0; low < 256; low++) {
            assertEquals("low byte " + low, 2, ReceiverEndpoint.address(low)[0] & 3);
        }
    }

    @Test
    public void returnsActualBoundPortAndStopsAfterSuccess() {
        List<Integer> attempts = new ArrayList<>();
        int bound = ReceiverEndpoint.listen(port -> {
            attempts.add(port);
            if (port == 7000) return -1;
            if (port == 7001) return 0;
            return 7012;
        });
        assertEquals(Arrays.asList(7000, 7001, 7002), attempts);
        assertEquals(7012, bound);
    }

    @Test
    public void failsAfterTryingEveryAllowedPortOnce() {
        List<Integer> attempts = new ArrayList<>();
        int bound = ReceiverEndpoint.listen(port -> {
            attempts.add(port);
            return 0;
        });
        assertEquals(Arrays.asList(7000, 7001, 7002, 7003, 7004, 7005, 7006, 7007, 7008, 7009), attempts);
        assertEquals(-1, bound);
    }
}
