package dev.spacepro.privateprofile.qa;

import android.content.Context;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.os.Binder;
import android.os.CancellationSignal;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelFileDescriptor;
import android.provider.DocumentsContract.Document;
import android.provider.DocumentsContract.Root;
import android.provider.DocumentsProvider;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;

public final class PrivateProfileProvider extends DocumentsProvider {
    private static final String FLCLASH = "com.follow.clash";
    // Signing certificate of the official FlClash Android v0.9.5 release.
    private static final byte[] RELEASE_SIGNER = decodeHex("2859e236b6c1c6073773752678c52e8e902a9503ae9beed6729ca999c376841c");
    private static final String DIRECTORY = "root";
    private static final String PROFILE = "single-profile";
    private static final String TITLE = "PICO 私有配置";
    private static final String PUBLIC_NAME = "PICO-personal-matched.yaml";
    private static final String YAML = "application/yaml";
    private static final long MAX_AGE_MS = 180_000;
    private static final String[] ROOT_COLUMNS = { Root.COLUMN_ROOT_ID, Root.COLUMN_DOCUMENT_ID, Root.COLUMN_TITLE, Root.COLUMN_ICON, Root.COLUMN_FLAGS, Root.COLUMN_MIME_TYPES };
    private static final String[] DOCUMENT_COLUMNS = { Document.COLUMN_DOCUMENT_ID, Document.COLUMN_DISPLAY_NAME, Document.COLUMN_MIME_TYPE, Document.COLUMN_FLAGS, Document.COLUMN_SIZE };

    private static byte[] decodeHex(String hex) {
        byte[] result = new byte[hex.length() / 2];
        for (int i = 0; i < result.length; i++) {
            result[i] = (byte) Integer.parseInt(hex.substring(i * 2, i * 2 + 2), 16);
        }
        return result;
    }

    @Override public boolean onCreate() {
        purgeExpired();
        return true;
    }

    private File file() {
        purgeExpired();
        return new File(getContext().getFilesDir(), "pending.yaml");
    }

    private void purgeExpired() {
        File[] entries = getContext().getFilesDir().listFiles();
        if (entries == null) return;
        long cutoff = System.currentTimeMillis() - MAX_AGE_MS;
        for (File entry : entries) {
            String name = entry.getName();
            if ((name.equals("pending.yaml") || name.matches("\\.delivery-[0-9a-f]{24}|(?:read|end)-[0-9]+"))
                    && entry.lastModified() < cutoff) entry.delete();
            if (name.equals(".pickup-lock") && entry.isDirectory() && entry.lastModified() < cutoff) {
                File[] tokens = entry.listFiles();
                if (tokens != null) for (File token : tokens) {
                    if (token.getName().matches("[0-9a-f]{24}") && token.lastModified() < cutoff) token.delete();
                }
                entry.delete();
            }
        }
    }

    private boolean isFlClash() {
        PackageManager pm = getContext().getPackageManager();
        int uid = Binder.getCallingUid();
        try {
            if (pm.getApplicationInfo(FLCLASH, 0).uid != uid
                    || !pm.hasSigningCertificate(FLCLASH, RELEASE_SIGNER, PackageManager.CERT_INPUT_SHA256)) return false;
            String caller = getCallingPackage();
            if (caller != null) return FLCLASH.equals(caller);
            String[] packages = pm.getPackagesForUid(uid);
            return packages != null && packages.length == 1 && FLCLASH.equals(packages[0]);
        } catch (PackageManager.NameNotFoundException ignored) {
            return false;
        }
    }

    private void requireMetadataAccess() {
        if (isFlClash()) return;
        Context context = getContext();
        if (context.checkCallingOrSelfPermission("android.permission.MANAGE_DOCUMENTS") == PackageManager.PERMISSION_GRANTED) return;
        throw new SecurityException("Use the Android system file picker.");
    }

    private static void add(MatrixCursor cursor, MatrixCursor.RowBuilder row, String key, Object value) {
        if (cursor.getColumnIndex(key) >= 0) row.add(key, value);
    }

    @Override public Cursor queryRoots(String[] projection) {
        requireMetadataAccess();
        MatrixCursor cursor = new MatrixCursor(projection != null ? projection : ROOT_COLUMNS);
        MatrixCursor.RowBuilder row = cursor.newRow();
        add(cursor, row, Root.COLUMN_ROOT_ID, DIRECTORY);
        add(cursor, row, Root.COLUMN_DOCUMENT_ID, DIRECTORY);
        add(cursor, row, Root.COLUMN_TITLE, TITLE);
        add(cursor, row, Root.COLUMN_ICON, android.R.drawable.ic_secure);
        add(cursor, row, Root.COLUMN_FLAGS, Root.FLAG_LOCAL_ONLY);
        add(cursor, row, Root.COLUMN_MIME_TYPES, YAML + "\ntext/yaml\ntext/plain\napplication/octet-stream");
        return cursor;
    }

    private void addDocument(MatrixCursor cursor, String id) throws FileNotFoundException {
        boolean root = DIRECTORY.equals(id);
        if (!root && (!PROFILE.equals(id) || !file().isFile())) throw new FileNotFoundException();
        MatrixCursor.RowBuilder row = cursor.newRow();
        add(cursor, row, Document.COLUMN_DOCUMENT_ID, id);
        add(cursor, row, Document.COLUMN_DISPLAY_NAME, root ? TITLE : PUBLIC_NAME);
        add(cursor, row, Document.COLUMN_MIME_TYPE, root ? Document.MIME_TYPE_DIR : YAML);
        add(cursor, row, Document.COLUMN_FLAGS, 0);
        add(cursor, row, Document.COLUMN_SIZE, root ? null : file().length());
    }

    @Override public Cursor queryDocument(String documentId, String[] projection) throws FileNotFoundException {
        requireMetadataAccess();
        MatrixCursor cursor = new MatrixCursor(projection != null ? projection : DOCUMENT_COLUMNS);
        addDocument(cursor, documentId);
        return cursor;
    }

    @Override public Cursor queryChildDocuments(String parentDocumentId, String[] projection, String sortOrder) throws FileNotFoundException {
        requireMetadataAccess();
        if (!DIRECTORY.equals(parentDocumentId)) throw new FileNotFoundException();
        MatrixCursor cursor = new MatrixCursor(projection != null ? projection : DOCUMENT_COLUMNS);
        if (file().isFile()) addDocument(cursor, PROFILE);
        return cursor;
    }

    @Override public ParcelFileDescriptor openDocument(String id, String mode, CancellationSignal signal) throws FileNotFoundException {
        if (!isFlClash()) throw new SecurityException("Only FlClash can read the selected profile.");
        if (!PROFILE.equals(id) || !"r".equals(mode)) throw new FileNotFoundException();
        if (signal != null) signal.throwIfCanceled();
        File source = file();
        // A late close on an old descriptor cannot acknowledge a different
        // pending document. The CLI owns the single slot until it clears it.
        try {
            android.system.StructStat stat = android.system.Os.stat(source.getPath());
            File readMarker = new File(getContext().getFilesDir(), "read-" + stat.st_ino);
            File endMarker = new File(getContext().getFilesDir(), "end-" + stat.st_ino);
            final ParcelFileDescriptor[] observer = new ParcelFileDescriptor[1];
            ParcelFileDescriptor result = ParcelFileDescriptor.open(source, ParcelFileDescriptor.MODE_READ_ONLY,
                new Handler(Looper.getMainLooper()), failure -> {
                    try (ParcelFileDescriptor check = observer[0]) {
                        if (failure != null || check == null) return;
                        if (android.system.Os.lseek(check.getFileDescriptor(), 0, android.system.OsConstants.SEEK_CUR) >= stat.st_size) {
                            endMarker.createNewFile();
                        }
                        readMarker.createNewFile();
                    } catch (android.system.ErrnoException | IOException ignored) {}
                });
            try {
                observer[0] = ParcelFileDescriptor.dup(result.getFileDescriptor());
                return result;
            } catch (IOException ex) {
                result.close();
                throw ex;
            }
        } catch (android.system.ErrnoException | IOException ex) {
            throw new FileNotFoundException();
        }
    }

    @Override public boolean isChildDocument(String parentId, String docId) {
        requireMetadataAccess();
        return DIRECTORY.equals(parentId) && PROFILE.equals(docId) && file().isFile();
    }
}
