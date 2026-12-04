{{ flashSession.output() }}
<p class="text-end small text-danger mb-2">* harus diisi</p>
{{ tag.form(['action': action, 'enctype': 'multipart/form-data']) }}
	<div class="mb-3">
		<label class="form-label fw-semibold">Kategori <span class="text-danger">*</span></label>
		{{ tag.selectField('product_category_id', categories, product.productCategoryId, ['class': 'form-select']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama Produk <span class="text-danger">*</span></label>
		{{ tag.inputText('name', product.name, ['class': 'form-control', 'placeholder': 'Nama']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Satuan Produk <span class="text-danger">*</span></label>
		{{ tag.inputText('stock_unit', product.stockUnit, ['class': 'form-control', 'placeholder': 'Satuan produk']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Deskripsi Produk</label>
		{{ tag.inputTextarea('description', product.description, ['class': 'form-control summernote', 'placeholder': 'Deskripsi produk']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Gambar</label>
		{{ tag.inputFile('new_picture', null, ['class': 'form-control']) }}
		{% if product.id and product.picture %}
			<img src="/assets/image/{{ product.picture }}">
			<a href="javascript:void(0)" class="delete" data-id="{{ product.id }}">
				<i class="fa-regular fa-trash-can fa-2x"></i>
			</a>
			<script>
				document.querySelector('.delete').addEventListener('click', event => {
					if (event.preventDefault(), confirm('Anda yakin menghapus gambar ini ?')) {
						let form = document.createElement('form');
						form.method = 'POST',
						form.action = '/admin/products/' + event.target.parentNode.dataset.id + '/delete_picture?next={{ next }}',
						document.body.appendChild(form),
						form.submit()
					}
				}, false)
			</script>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Produk Ditampilkan ?</label>
		<label class="form-check form-check-inline">{{ tag.inputRadio('published', 1, ['class': 'form-check-input', 'checked': product.published ? true : null, 'id': 'published_' ~ 1]) }} <span class="form-check-label">Y</span></label>a&nbsp;&nbsp;
		<label class="form-check form-check-inline">{{ tag.inputRadio('published', 0, ['class': 'form-check-input', 'checked': product.published ? null : true, 'id': 'published_' ~ 0]) }} <span class="form-check-label">T</span></label>idak
		<div class="form-text">Pilih "Ya" jika Anda ingin menampilkan jenis produk ini atau "Tidak" jika Anda tidak ingin menampilkan jenis produk ini</div>
	</div>
	<div class="mb-3">
		<button type="submit" class="btn btn-primary">SIMPAN</button>&nbsp;
		<a type="button" href="/admin/products" class="btn btn-warning">BATAL</a>
	</div>
{{ tag.close('form') }}
