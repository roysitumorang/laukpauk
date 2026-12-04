{{ flashSession.output() }}
<p class="text-end small text-danger mb-2">* harus diisi</p>
<form method="POST" action="{{ action }}" enctype="multipart/form-data">
	<div class="mb-3">
		<label class="form-label fw-semibold">Kategori <span class="text-danger">*</span></label>
		<select class="form-select" name="product_category_id">
		{% for category in categories %}
			<option value="{{ category.id }}"{% if category.id == product.category.id %} selected{% endif %}>{% if category.parentId %}--{% endif %}{{ category.name }} ({{ category.totalProducts }})</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama Produk <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="name" value="{{ product.name }}" placeholder="Nama Produk" placeholder="Nama">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Satuan Produk <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="stock_unit" value="{{ product.stockUnit }}" placeholder="Satuan Produk" placeholder="Satuan produk">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Deskripsi Produk</label>
		<textarea name="description" id="description" class="form-control summernote" placeholder="Deskripsi produk">{{ product.description }}</textarea>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Harga <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="price" value="{{ userProduct.price }}" placeholder="Harga" placeholder="Harga">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Stok <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="stock" value="{{ userProduct.stock }}" placeholder="Stok" placeholder="Stok">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Gambar</label>
		<input class="form-control" type="file" name="picture">
		{% if product.id and product.picture %}
		<img src="/assets/image/{{ product.picture }}">
		<a href="javascript:void(0)" class="delete" data-id="{{ product.id }}">
			<i class="fa-regular fa-trash-can fa-2x"></i>
		</a>
		<script>
			let removal_link = document.querySelector('.delete');
			removal_link.onclick = () => {
				if (confirm('Anda yakin menghapus gambar ini ?')) {
					let form = document.createElement('form');
					form.method = 'POST',
					form.action = '/products/' + removal_link.dataset.id + '/delete_picture?next={{ next }}',
					document.body.appendChild(form),
					form.submit()
				}
			}
		</script>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Produk Ditampilkan ?</label>
		<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="1"{% if product.published %} checked{% endif %}> <span class="form-check-label">Y</span></label>a&nbsp;&nbsp;
		<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="0"{% if !product.published %} checked{% endif %}> <span class="form-check-label">T</span></label>idak
		<div class="form-text">Pilih "Ya" jika Anda ingin menampilkan jenis produk ini atau "Tidak" jika Anda tidak ingin menampilkan jenis produk ini</div>
	</div>
	<div class="mb-3">
		<input type="submit" value="SIMPAN" class="btn btn-primary">&nbsp;
		<a type="button" href="/products" class="btn btn-warning">BATAL</a>
	</div>
</form>
