{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<div class="mb-3">
		<label class="form-label fw-semibold">Versi</label>
		<input class="form-control" type="text" name="version" value="{{ release.version }}" maxlength="10" placeholder="Versi">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tipe User</label>
		{% for userType in userTypes %}
		<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="user_type" value="{{ userType }}"{% if release.userType == userType %} checked{% endif %}> <span class="form-check-label">{{ userType }}</span></label>
		{% endfor %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Fitur</label>
		<textarea class="form-control" name="features" placeholder="Fitur" rows="10">{{ release.features }}</textarea>
	</div>
	<div class="mb-3">
		<a type="button" href="/admin/releases" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> KEMBALI</a>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</div>
</form>
