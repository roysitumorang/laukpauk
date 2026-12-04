{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama</label>
		<input type="text" name="name" value="{{ notificationTemplate.name }}" placeholder="Nama" class="form-control">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Teks</label>
		<input type="text" name="title" value="{{ notificationTemplate.title }}" placeholder="Teks" class="form-control">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Link Admin</label>
		<input type="text" name="admin_target_url" value="{{ notificationTemplate.adminTargetUrl }}" placeholder="Link Admin" class="form-control">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Link Merchant</label>
		<input type="text" name="merchant_target_url" value="{{ notificationTemplate.merchantTargetUrl }}" placeholder="Link Merchant" class="form-control">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Link Mobile Lama</label>
		<input type="text" name="old_mobile_target_url" value="{{ notificationTemplate.oldMobileTargetUrl }}" placeholder="Link Mobile Lama" class="form-control">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Link Mobile Baru</label>
		<input type="text" name="new_mobile_target_url" value="{{ notificationTemplate.newMobileTargetUrl }}" placeholder="Link Mobile Baru" class="form-control">
	</div>
	<div class="mb-3">
		<a type="button" href="/admin/notification_templates" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> KEMBALI</a>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</div>
</form>
