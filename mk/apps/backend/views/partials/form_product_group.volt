{{ flashSession.output() }}
<form method="POST" action="{{ action }}">
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<strong>Nama:</strong>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="name" value="{{ productGroup.name }}" placeholder="Nama">
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<strong>Link:</strong>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="url" value="{{ productGroup.url }}" placeholder="Link">
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<strong>Tampilkan:</strong>
		</div>
		<div class="col-sm-6 col-lg">
			<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="1"{% if productGroup.published %} checked{% endif %}> <span class="form-check-label">Ya</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="0"{% if !productGroup.published %} checked{% endif %}> <span class="form-check-label">Tidak</span></label>
		</div>
	</div>
	<div class="mb-3">
		<a type="button" href="/admin/product_groups" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> Kembali</a>
		<button type="submit" class="btn btn-primary">SIMPAN</button>
	</div>
</form>
