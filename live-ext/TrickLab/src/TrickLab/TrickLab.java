package TrickLab;

import gearth.extensions.Extension;
import gearth.extensions.ExtensionInfo;
import gearth.protocol.HMessage;
import gearth.protocol.HPacket;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileWriter;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.PrintWriter;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.*;
import java.util.concurrent.*;

/**
 * TrickLab — live packet trick harness for Habbo Origins via G-Earth (Shockwave fork).
 * Arms one-shot rules on header ids: dup / drop / delay, plus inject & replay.
 * Safety rails: dup<=3, delay 50..2000ms, one-shot rules, 'safe' panics everything off.
 */
@ExtensionInfo(
        Title       = "TrickLab",
        Description = "Duplicate / drop / delay / replay / inject harness (Habbo-Sandbox lab tool)",
        Version     = "1.0",
        Author      = "Habbo-Sandbox"
)
public class TrickLab extends Extension {

    private static final int REPLAY_CAP = 200;
    private static final long INJECT_MIN_SPACING_MS = 1000;

    /** One-shot armed rule. */
    private static final class Rule {
        final String mode;            // DUP | DROP | DELAY
        final int headerId;
        final HMessage.Direction dir;
        final int arg;                // dup count or delay ms
        volatile boolean fired;
        Rule(String mode, int headerId, HMessage.Direction dir, int arg) {
            this.mode = mode; this.headerId = headerId; this.dir = dir; this.arg = arg;
        }
    }

    private final List<Rule> rules = new CopyOnWriteArrayList<>();
    private final Deque<byte[]> matchedHistory = new ConcurrentLinkedDeque<>();
    private final ScheduledExecutorService scheduler = Executors.newSingleThreadScheduledExecutor(r -> {
        Thread t = new Thread(r, "tricklab-actions"); t.setDaemon(true); return t;
    });
    private volatile boolean logging = true;
    private volatile long lastInjectMs = 0;

    // ------------------------------------------------------------------
    // Guided session driver (Y-to-continue wizard) + passive recorder
    // ------------------------------------------------------------------

    private static final String TRACE_DIR = "d:\\Habbo-Sandbox\\LIVE_TRACES";
    /** tag, title, instruction shown to user */
    private static final String[][] PHASES = {
        {"L1", "LOGIN + HOTEL VIEW",  "fresh login, pick your server, reach hotel view, idle ~60 seconds"},
        {"L2", "NAVIGATION",          "open navigator, enter YOUR private room, walk a bit, then visit one public room, then back to hotel view"},
        {"L3", "SELF-TRADE",          "trade with your own alt once fully (accepted) and once declined halfway"},
        {"L4", "ECONOMY",             "browse catalog pages, buy the cheapest item once, place it and pick it up again"},
        {"L5", "FISHING / MINIGAME",  "fish normally for a few minutes (or one round of your usual minigame)"},
        {"L6", "SOCIAL / CHAT",       "whisper, shout, send one messenger message, add/remove friend with your alt"},
        {"L7", "WIRED / FURNI",       "place a furni, rotate it, pick it up; one wired trigger+effect if you have some"},
        {"CX", "FREE CAPTURE",        "anything else you want recorded"}
    };

    private final boolean driverMode;
    private PrintWriter recorder;
    private String phaseTag = "PRE";
    private String phaseName = "before wizard / misc";
    private final Map<Integer, long[]> hdrHist = new HashMap<>();      // hdr -> {c>s, s>c}
    private final Map<Integer, byte[]> hdrSample = new HashMap<>();    // hdr -> first raw bytes
    private final Map<String, long[]> phaseStats = new LinkedHashMap<>(); // "TAG|name" -> {c>s, s>c}
    private long phaseTotal = 0;
    private long grandTotal = 0;

    public TrickLab(String[] args) {
        super(args);
        this.driverMode = Arrays.stream(args).noneMatch("--nodriver"::equalsIgnoreCase);
    }

    @Override
    public void initExtension() {
        intercept(HMessage.Direction.TOSERVER, this::onTraffic);
        intercept(HMessage.Direction.TOCLIENT, this::onTraffic);
        if (driverMode) {
            writeToConsole("[TrickLab] online (DRIVER mode: guided capture, press Y between steps).");
            Thread w = new Thread(this::wizardLoop, "tricklab-driver");
            w.setDaemon(true);
            w.start();
        } else {
            writeToConsole("[TrickLab] online; type 'help' in its console.");
            Thread console = new Thread(this::consoleLoop, "tricklab-console");
            console.setDaemon(true);
            console.start();
        }
    }

    @Override
    public void onStartConnection() {
        writeToConsole("[TrickLab] session started — rules kept, history cleared.");
        matchedHistory.clear();
    }

    @Override
    public void onEndConnection() {
        writeToConsole("[TrickLab] session ended.");
    }

    private void onTraffic(HMessage msg) {
        final byte[] bytes = msg.getPacket().toBytes();
        final int hdr = msg.getPacket().headerId();
        final HMessage.Direction dir = msg.getDestination();

        if (recorder != null) {
            recorder.printf("%d %s hdr=%d len=%d %s%n", System.currentTimeMillis(),
                    dir == HMessage.Direction.TOSERVER ? "C>S" : "S>C", hdr, bytes.length,
                    (bytes.length <= 384 ? hex(bytes) : hex(Arrays.copyOf(bytes, 384)) + "...trunc"));
            int di = dir == HMessage.Direction.TOSERVER ? 0 : 1;
            phaseStats.computeIfAbsent(phaseTag + "|" + phaseName, k -> new long[2])[di]++;
            hdrHist.computeIfAbsent(hdr, k -> new long[2])[di]++;
            hdrSample.putIfAbsent(hdr, bytes);
            phaseTotal++; grandTotal++;
            if (phaseTotal % 25 == 0)
                System.out.print("\r  [" + phaseTag + "] recording... " + phaseTotal + " packets  ");
        }

        if (logging) {
            writeToConsole(String.format("[%s] hdr=%d len=%d body=%s",
                    dir == HMessage.Direction.TOSERVER ? "C>S" : "S>C",
                    hdr, bytes.length, hex(bytes)));
        }

        matchedHistory.addLast(bytes);
        while (matchedHistory.size() > REPLAY_CAP) matchedHistory.pollFirst();

        for (Rule r : rules) {
            if (r.fired || r.headerId != hdr || r.dir != dir) continue;
            r.fired = true;
            switch (r.mode) {
                case "DUP" -> {
                    final int copies = Math.min(Math.max(r.arg, 1), 3);
                    for (int i = 1; i <= copies; i++) {
                        final int k = i;
                        final long delayMs = 50L * i;
                        scheduler.schedule(() -> sendCopy(dir, bytes, "dup#" + k), delayMs, TimeUnit.MILLISECONDS);
                    }
                    logAction("DUP x" + copies, hdr, dir);
                }
                case "DROP" -> {
                    msg.setBlocked(true);
                    logAction("DROP (blocked original)", hdr, dir);
                }
                case "DELAY" -> {
                    final long ms = Math.min(Math.max(r.arg, 50), 2000);
                    msg.setBlocked(true);
                    scheduler.schedule(() -> sendCopy(dir, bytes, "delayed"), ms, TimeUnit.MILLISECONDS);
                    logAction("DELAY " + ms + "ms", hdr, dir);
                }
                default -> { }
            }
        }
        rules.removeIf(r -> r.fired);
    }

    private void sendCopy(HMessage.Direction dir, byte[] bytes, String tag) {
        try {
            HPacket copy = new HPacket(bytes);
            boolean ok = (dir == HMessage.Direction.TOSERVER) ? sendToServer(copy) : sendToClient(copy);
            writeToConsole("[TrickLab] " + tag + " " + (ok ? "sent" : "FAILED"));
        } catch (Throwable t) {
            writeToConsole("[TrickLab] " + tag + " exception: " + t);
        }
    }

    private void logAction(String what, int hdr, HMessage.Direction dir) {
        writeToConsole(String.format("[TrickLab] %s on hdr=%d (%s)", what, hdr,
                dir == HMessage.Direction.TOSERVER ? "C>S" : "S>C"));
    }

    // ------------------------------------------------------------------
    // Recorder internals
    // ------------------------------------------------------------------

    private String stamp;

    private void recordRotate(String tag, String name, String skipped) {
        closePhaseAndReport();
        phaseTag = tag;
        phaseName = name + (("s".equalsIgnoreCase(skipped)) ? " (SKIPPED)" : "");
        try {
            File dir = new File(TRACE_DIR);
            if (!dir.exists()) dir.mkdirs();
            String safe = (tag + "_" + name).replaceAll("[^A-Za-z0-9_-]+", "_");
            File f = new File(dir, stamp + "_" + safe + ".log");
            recorder = new PrintWriter(new FileWriter(f, true), true);
            recorder.println("# phase=" + tag + " " + name + " started=" + LocalDateTime.now()
                    + (skipped != null && skipped.equalsIgnoreCase("s") ? " SKIPPED" : ""));
        } catch (IOException e) {
            System.out.println("[TrickLab] cannot open trace file: " + e);
            recorder = null;
        }
        phaseTotal = 0;
    }

    private void closePhaseAndReport() {
        if (recorder != null) {
            recorder.flush();
            recorder.close();
            recorder = null;
        }
        long[] ph = phaseStats.get(phaseTag + "|" + phaseName);
        if (ph != null && (ph[0] + ph[1]) > 0)
            System.out.printf("  [%s] captured %d packets  (C>S %d / S>C %d)%n",
                    phaseTag, ph[0] + ph[1], ph[0], ph[1]);
    }

    private void recordFinish() {
        closePhaseAndReport();
        File dir = new File(TRACE_DIR);
        File sum = new File(dir, stamp + "_SUMMARY.txt");
        File hdrs = new File(dir, stamp + "_HEADERS.md");
        try (PrintWriter sw = new PrintWriter(new FileWriter(sum))) {
            sw.println("TrickLab session " + stamp + " — grand total " + grandTotal + " packets");
            sw.println();
            sw.println("phase | C>S | S>C | total");
            for (Map.Entry<String, long[]> e : phaseStats.entrySet()) {
                String[] parts = e.getKey().split("\\|", 2);
                long[] v = e.getValue();
                sw.printf("%s | %d | %d | %d%n", e.getKey(), v[0], v[1], v[0] + v[1]);
                if (parts.length == 2) sw.println("      ^^ " + parts[1]);
            }
        } catch (IOException e) {
            System.out.println("[TrickLab] summary write failed: " + e);
        }
        try (PrintWriter hw = new PrintWriter(new FileWriter(hdrs))) {
            hw.println("# Header ids seen — session " + stamp);
            hw.println();
            hw.println("| hdr | C>S | S>C | total | sample (first 16 B) |");
            hw.println("| --- | --- | --- | --- | --- |");
            hdrHist.entrySet().stream()
                    .sorted(Comparator.<Map.Entry<Integer, long[]>>comparingLong(e -> -(e.getValue()[0] + e.getValue()[1])))
                    .limit(60)
                    .forEach(e -> {
                        byte[] s = hdrSample.getOrDefault(e.getKey(), new byte[0]);
                        byte[] cut = Arrays.copyOf(s, Math.min(16, s.length));
                        hw.printf("| %d | %d | %d | %d | `%s` |%n",
                                e.getKey(), e.getValue()[0], e.getValue()[1],
                                e.getValue()[0] + e.getValue()[1], hex(cut));
                    });
        } catch (IOException e) {
            System.out.println("[TrickLab] headers write failed: " + e);
        }
        System.out.println();
        System.out.println("==============================================");
        System.out.println(" Session complete: " + grandTotal + " packets recorded.");
        System.out.println(" Summary : " + sum);
        System.out.println(" Headers : " + hdrs + "  <- paste top rows into TRICK_MAP.md");
        System.out.println("==============================================");
    }

    private static String readLineSafe(BufferedReader br) {
        try { return br.readLine(); } catch (Exception e) { return "q"; }
    }

    /** Guided Y-per-phase capture wizard. */
    private void wizardLoop() {
        stamp = LocalDateTime.now().format(DateTimeFormatter.ofPattern("yyyyMMdd_HHmmss"));
        System.out.println();
        System.out.println("==================================================");
        System.out.println(" TrickLab SESSION DRIVER — passive recorder armed");
        System.out.println(" Recording silently. Just do each step in-game,");
        System.out.println(" then come back here and press Y (or Enter).");
        System.out.println("   s = skip this phase   q = end session now");
        System.out.println("==================================================");

        phaseTag = "PRE"; phaseName = "waiting for first traffic";
        phaseStats.clear(); grandTotal = 0; hdrHist.clear(); hdrSample.clear();
        try {
            File d = new File(TRACE_DIR); if (!d.exists()) d.mkdirs();
            recorder = new PrintWriter(new FileWriter(new File(d, stamp + "_PRE_misc.log"), true), true);
            recorder.println("# PRE phase " + LocalDateTime.now());
        } catch (IOException e) {
            System.out.println("[TrickLab] cannot start recorder: " + e);
            return;
        }

        BufferedReader br = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        boolean quitEarly = false;
        for (String[] ph : PHASES) {
            System.out.println();
            System.out.println("--------------------------------------------------");
            System.out.println("PHASE " + ph[0] + " — " + ph[1]);
            System.out.println("  DO THIS NOW: " + ph[2]);
            System.out.print("  >>> press Y (Enter) when done | s=skip | q=end session > ");
            System.out.flush();
            String ans = readLineSafe(br);
            if (ans != null && ans.trim().equalsIgnoreCase("q")) { quitEarly = true; break; }
            recordRotate(ph[0], ph[1], ans);
            if (ans != null && ans.trim().equalsIgnoreCase("s"))
                System.out.println("  (phase marked SKIPPED)");
        }
        recordFinish();
        System.out.println("Driver finished. Type 'help' for trick commands, or rerun RUN.cmd for a fresh wizard.");
    }

    // __MAINPLACEHOLDER__

    private void consoleLoop() {
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        while (true) {
            System.out.print("tricklab> ");
            System.out.flush();
            final String line;
            try { line = in.readLine(); } catch (Exception e) { return; }
            if (line == null) return;
            try { exec(line.trim()); } catch (Throwable t) { System.out.println("ERR: " + t); }
        }
    }

    private void exec(String line) {
        if (line.isEmpty()) return;
        String[] tok = line.split("\\s+");
        switch (tok[0].toLowerCase(Locale.ROOT)) {
            case "help" -> System.out.println(
                    "log on|off                 toggle traffic log\n" +
                    "arm dup <hdr> <dir> <n>    duplicate next match (n<=3)\n" +
                    "arm drop <hdr> <dir>       swallow next match\n" +
                    "arm delay <hdr> <dir> <ms> resend next match after ms (50..2000)\n" +
                    "rules                      list armed rules\n" +
                    "disarm all | <idx>         clear one/all rules\n" +
                    "inject <dir> <hex>         send raw wire bytes once (>=1s apart)\n" +
                    "replay [n]                 resend last n buffered packets (<=5)\n" +
                    "hdr                        print recent hdr ids seen\n" +
                    "safe                       disarm everything (panic)");

            case "log" -> logging = !"off".equalsIgnoreCase(tok[1]);

            case "arm" -> {
                String mode = tok[1].toUpperCase(Locale.ROOT);
                int hdr = Integer.parseInt(tok[2]);
                HMessage.Direction dir = parseDir(tok[3]);
                int arg = (tok.length > 4) ? Integer.parseInt(tok[4]) : 0;
                if ("DUP".equals(mode) && (arg < 1 || arg > 3)) { System.out.println("dup count 1..3 only"); return; }
                if ("DELAY".equals(mode) && (arg < 50 || arg > 2000)) { System.out.println("delay 50..2000ms only"); return; }
                rules.add(new Rule(mode, hdr, dir, arg));
                System.out.println("armed " + mode + " hdr=" + hdr + " " + dir);
            }

            case "rules" -> {
                int i = 0;
                for (Rule r : rules)
                    System.out.println((i++) + ": " + r.mode + " hdr=" + r.headerId + " " + r.dir + " arg=" + r.arg + (r.fired ? " (fired)" : ""));
                if (i == 0) System.out.println("(none)");
            }

            case "disarm" -> {
                if (tok.length < 2 || "all".equalsIgnoreCase(tok[1])) { rules.clear(); System.out.println("cleared"); }
                else {
                    int idx = Integer.parseInt(tok[1]);
                    if (idx >= 0 && idx < rules.size()) System.out.println("removed " + rules.remove(idx).mode);
                    else System.out.println("bad index");
                }
            }

            case "safe" -> { rules.clear(); System.out.println("[safe] all rules disarmed."); }

            case "inject" -> {
                long now = System.currentTimeMillis();
                if (now - lastInjectMs < INJECT_MIN_SPACING_MS) { System.out.println("rate limit: wait 1s+"); return; }
                HMessage.Direction dir = parseDir(tok[1]);
                byte[] raw = hex(tok[2]);
                if (raw.length == 0) { System.out.println("bad hex"); return; }
                lastInjectMs = now;
                sendCopy(dir, raw, "inject");
            }

            case "replay" -> {
                int n = Math.min(tok.length > 1 ? Integer.parseInt(tok[1]) : 1, 5);
                Iterator<byte[]> it = matchedHistory.descendingIterator();
                long gap = 0;
                while (n-- > 0 && it.hasNext()) {
                    byte[] raw = it.next();
                    long d = gap;
                    scheduler.schedule(() -> sendCopy(HMessage.Direction.TOSERVER, raw, "replay"), d, TimeUnit.MILLISECONDS);
                    gap += 300;
                }
            }

            case "hdr" -> {
                int shown = 0;
                for (byte[] raw : matchedHistory) {
                    System.out.println("len=" + raw.length + " hdr=" + new HPacket(raw).headerId());
                    if (++shown >= 25) break;
                }
            }


            default -> System.out.println("unknown '" + tok[0] + "' (try help)");
        }
    }

    private static HMessage.Direction parseDir(String s) {
        if (s.equalsIgnoreCase("S>C")) return HMessage.Direction.TOCLIENT;
        if (s.equalsIgnoreCase("C>S")) return HMessage.Direction.TOSERVER;
        return HMessage.Direction.valueOf(s.toUpperCase(Locale.ROOT));
    }

    private static String hex(byte[] b) {
        StringBuilder sb = new StringBuilder(b.length * 3);
        for (byte v : b) sb.append(String.format("%02x ", v));
        return sb.toString().trim();
    }

    private static byte[] hex(String s) {
        String cleaned = s.replace(":", "").replace(",", " ").replaceAll("\\s+", "");
        if (cleaned.length() % 2 != 0) return new byte[0];
        byte[] out = new byte[cleaned.length() / 2];
        for (int i = 0; i < out.length; i++)
            out[i] = (byte) Integer.parseInt(cleaned.substring(i * 2, i * 2 + 2), 16);
        return out;
    }

    private static void launch(TrickLab dummyRefUnused, List<String> baseArgs, int port) {
        List<String> launch = new ArrayList<>(baseArgs);
        if (!launch.contains("--port")) { launch.add("--port"); launch.add(String.valueOf(port)); }
        new TrickLab(launch.toArray(new String[0])).run();
    }

    /** Finds live G-Earth extension ports and lets the user pick when several are up. */
    public static void main(String[] args) {
        List<String> argList = new ArrayList<>(Arrays.asList(args));
        for (int i = 0; i < argList.size() - 1; i++)
            if ("--port".equalsIgnoreCase(argList.get(i))) { new TrickLab(args).run(); return; }

        List<Integer> live = scanExtensionPorts(9092, 12);
        if (live.size() == 1) {
            System.out.println("[TrickLab] one G-Earth instance found on port " + live.get(0));
            launch(null, argList, live.get(0));
            return;
        }
        int port;
        if (live.isEmpty()) {
            System.out.println("[TrickLab] no G-Earth extension listener found on 9092..9103");
            System.out.print("enter port manually [9092]: ");
            String line = new Scanner(System.in).nextLine().trim();
            try { port = Integer.parseInt(line.isEmpty() ? "9092" : line); }
            catch (NumberFormatException nfe) { port = 9092; }
        } else {
            System.out.println("[TrickLab] multiple G-Earth instances detected:");
            for (int i = 0; i < live.size(); i++)
                System.out.println("  " + (i + 1) + ") port " + live.get(i));
            System.out.print("pick 1.." + live.size() + " [1]: ");
            String line = new Scanner(System.in).nextLine().trim();
            int sel;
            try { sel = Integer.parseInt(line.isEmpty() ? "1" : line); }
            catch (NumberFormatException nfe) { sel = 1; }
            sel = Math.max(1, Math.min(live.size(), sel));
            port = live.get(sel - 1);
        }
        System.out.println("[TrickLab] attaching to port " + port);
        launch(null, argList, port);
    }

    private static List<Integer> scanExtensionPorts(int base, int span) {
        List<Integer> found = new ArrayList<>();
        for (int p = base; p < base + span; p++) {
            try (Socket s = new Socket()) {
                s.connect(new InetSocketAddress("127.0.0.1", p), 150);
                found.add(p);
            } catch (IOException ignore) { /* closed, not a listener */ }
        }
        return found;
    }
}
