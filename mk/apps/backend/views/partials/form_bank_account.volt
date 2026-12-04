{{ flashSession.output() }}
{{ tag.form(['action': action]) }}
	<div class="mb-3">
		<label class="form-label fw-semibold">Bank</label>
		{{ tag.inputText('bank', bankAccount.bank, ['class': 'form-control', 'maxlength': 10, 'placeholder': 'Bank']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nomor Rekening</label>
		{{ tag.inputText('number', bankAccount.number, ['class': 'form-control', 'maxlength': 15, 'placeholder': 'Nomor Rekening']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama Pemegang Rekening</label>
		{{ tag.inputText('holder', bankAccount.holder, ['class': 'form-control', 'maxlength': 50, 'placeholder': 'Nama Pemegang Rekening']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tampilkan</label>
		<label class="form-check form-check-inline">{{ tag.inputRadio('published', 1, ['class': 'form-check-input', 'checked': bankAccount.published ? true : null, 'id': 'published_' ~ 1]) }} <span class="form-check-label">Y</span></label>a&nbsp;&nbsp;
		<label class="form-check form-check-inline">{{ tag.inputRadio('published', 0, ['class': 'form-check-input', 'checked': bankAccount.published ? null : true, 'id': 'published_' ~ 0]) }} <span class="form-check-label">T</span></label>idak
		<div class="form-text">Pilih "Ya" jika Anda ingin menampilkan jenis produk ini atau "Tidak" jika Anda tidak ingin menampilkan rekening ini</div>
	</div>
	<div class="mb-3">
		<a type="button" href="/admin/bank_accounts" class="btn btn-outline-secondary"><i class="fa-solid fa-chevron-left"></i> KEMBALI</a>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</div>
{{ tag.close('form') }}
