{{ flashSession.output() }}
<form method="POST" action="{{ action }}" enctype="multipart/form-data">
	<table class="table table-striped">
		<tr>
			<td>
				<b>Nama :</b>
			</td>
			<td>
				<input type="text" name="name" value="{{ salePackage.name }}" placeholder="Nama">
			</td>
		</tr>
		<tr>
			<td>
				<b>Harga :</b>
			</td>
			<td>
				<input type="text" name="price" value="{{ salePackage.price }}" placeholder="Harga">
			</td>
		</tr>
		<tr>
			<td>
				<b>Stok :</b>
			</td>
			<td>
				<input type="text" name="stock" value="{{ salePackage.stock }}" placeholder="Stok">
			</td>
		</tr>
		<tr>
			<td>
				<b>Gambar :</b>
			</td>
			<td>
				<input type="file" name="new_picture">
				{% if salePackage.picture %}
					<img src="/assets/image/{{ salePackage.picture | strtr(['.jpg': '300.jpg']) }}">
					<br>
					<a type="button" data-user-id="{{ salePackage.userId }}" data-id="{{ salePackage.id }}" class="btn btn-danger delete-picture"><i class="fa-solid fa-trash"></i> Hapus Gambar</a>
				{% endif %}
			</td>
		</tr>
		<tr>
			<td></td>
			<td><button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button></td>
		</tr>
	</table>
</form>
{% if salePackage.id %}
	{% if !newProducts.isEmpty() %}
		<form method="POST" action="/admin/users/{{ user.id }}/sale_packages/{{ salePackage.id }}/products/create">
			<table class="table table-striped">
				<tr>
					<td>
						<b>Produk :</b>
						<br>
						<select name="new_product[user_product_id]">
						{% for product in newProducts %}
							<option value="{{ product.userProductId }}"{% if product.userProductId == newProduct.userProductId %} selected{% endif %}>{{ product.name }} ({{ product.stockUnit }})</option>
						{% endfor %}
						</select>
					</td>
					<td>
						<b>Quantity :</b>
						<br>
						<select name="new_product[quantity]">
						{% for quantity in quantities %}
							<option value="{{ quantity }}"{% if quantity == newProduct.quantity %} selected{% endif %}>{{ quantity }}</option>
						{% endfor %}
						</select>
					</td>
					<td>
						<br>
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-plus"></i> TAMBAH</button>
					</td>
				</tr>
			</table>
		</form>
	{% endif %}
	<form method="POST" action="/admin/users/{{ user.id }}/sale_packages/{{ salePackage.id }}/products/update">
		<table class="table table-striped">
			<tr>
				<th>No</th>
				<th>Nama</th>
				<th>Harga</th>
				<th>Quantity</th>
				<th>#</th>
			</tr>
			{% for product in existingProducts %}
			<tr>
				<td>{{ product.rank }}</td>
				<td>{{ product.name }} ({{ product.stockUnit }})</td>
				<td>Rp. {{ product.price | number_format }}</td>
				<td>
					<select name="product[{{ product.id }}][quantity]">
					{% for quantity in quantities %}
						<option value="{{ quantity }}"{% if quantity == product.quantity %} selected{% endif %}>{{ quantity }}</option>
					{% endfor %}
					</select>
				</td>
				<td><a data-user-id="{{ user.id }}" data-sale-package-id="{{ salePackage.id }}" data-id="{{ product.id }}" class="delete"><i class="fa-solid fa-trash fa-2x"></i></a></td>
			</tr>
			{% endfor %}
			<tr>
				<td></td>
				<td></td>
				<td></td>
				<td></td>
				<td><button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button></td>
			</tr>
		</table>
	</form>
	<script>
		{% if salePackage.picture %}
		document.querySelector('.delete-picture').addEventListener('click', event => {
			if (event.preventDefault(), confirm('Anda yakin mau menghapus gambar ini ?')) {
				let form = document.createElement('form');
				form.method = 'POST',
				form.action = '/admin/users/' + event.target.dataset.userId + '/sale_packages/' + event.target.dataset.id + '/delete_picture',
				document.body.appendChild(form),
				form.submit()
			}
		}, false),
		{% endif %}
		document.querySelectorAll('.delete').forEach(item => {
			item.addEventListener('click', event => {
				if (event.preventDefault(), confirm('Anda yakin mau menghapus data ini ?')) {
					let form = document.createElement('form');
					form.method = 'POST',
					form.action = '/admin/users/' + item.dataset.userId + '/sale_packages/' + item.dataset.salePackageId + '/products/' + item.dataset.id + '/delete',
					document.body.appendChild(form),
					form.submit()
				}
			}, false)
		})
	</script>
{% endif %}
