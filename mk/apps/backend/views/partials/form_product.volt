{{ flashSession.output() }}
<i style="float:right"><font color="red"><b>*</b> harus diisi</font></i>
{{ tag.form(['action': action, 'enctype': 'multipart/form-data']) }}
	<table class="table table-striped">
		<tr>
			<td>
				<b><font color="#000099">Kategori</font> <font color="red">*</font></b>
				<br>
				{{ tag.selectField('product_category_id', categories, product.productCategoryId, []) }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Nama Produk</font> <font color="red">*</font></b>
				<br>
				{{ tag.inputText('name', product.name, ['size': 30, 'placeholder': 'Nama']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Satuan Produk</font> <font color="red">*</font></b>
				<br>
				{{ tag.inputText('stock_unit', product.stockUnit, ['size': 30, 'placeholder': 'Satuan produk']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Deskripsi Produk</font></b><br>
				{{ tag.inputTextarea('description', product.description, ['class': 'summernote', 'placeholder': 'Deskripsi produk']) }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Gambar</font></b>
				<br>
				{{ tag.inputFile('new_picture') }}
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
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Produk Ditampilkan ?</font></b>
				<br>
				{{ tag.inputRadio('published', 1, ['checked': product.published ? true : null, 'id': 'published_' ~ 1]) }} Ya&nbsp;&nbsp;
				{{ tag.inputRadio('published', 0, ['checked': product.published ? null : true, 'id': 'published_' ~ 0]) }} Tidak
				<br>
				<i>Pilih "Ya" jika Anda ingin menampilkan jenis produk ini atau "Tidak" jika Anda tidak ingin menampilkan jenis produk ini</i>
			</td>
		</tr>
		<tr>
			<td>
				<button type="submit" class="btn btn-primary">SIMPAN</button>&nbsp;
				<a type="button" href="/admin/products" class="btn btn-warning">BATAL</a>
			</td>
		</tr>
	</table>
{{ tag.close('form') }}
