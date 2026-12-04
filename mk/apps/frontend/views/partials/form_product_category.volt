{{ flashSession.output() }}
<form method="POST" action="{{ action }}" enctype="multipart/form-data">
	<div class="mb-3">
		<b><span style="color:#FFFFFF">Input Kategori</span></b>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Nama</b>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="name" value="{{ category.name }}" placeholder="Nama">
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Permalink</b>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="new_permalink" value="{{ category.newPermalink }}" placeholder="Permalink"><div class="form-text">Kosongkan jika Anda ingin system mengisi permalink secara otomatis</div>
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Icon</b>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="file" name="picture">
		</div>
	</div>
	{% if category.picture %}
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			&nbsp;
		</div>
		<div class="col-sm-6 col-lg">
			<a class="image-popup-no-margins" href="/assets/image/{{ category.picture }}">
				<img src="{{ category.thumbnail }}">
			</a>
			<br>
			<a href="javascript:void(0)" class="delete" data-user-id="{{ user.id }}" data-id="{{ category.id }}">
				<i class="fa-regular fa-trash-can fa-2x"></i>
			</a>
			<script>
				let removal_link = document.querySelector('.delete');
				removal_link.onclick = () => {
					if (confirm('Anda yakin menghapus gambar ini ?')) {
						let form = document.createElement('form');
						form.method = 'POST',
						form.action = '/product_categories/' + removal_link.dataset.id + '/delete_picture',
						document.body.appendChild(form),
						form.submit()
					}
				}
			</script>
		</div>
	</div>
	{% endif %}
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Status</b>
		</div>
		<div class="col-sm-6 col-lg">
			<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="0"{% if !category.published %} checked{% endif %}> <span class="form-check-label">Sembunyikan</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="published" value="1"{% if category.published %} checked{% endif %}> <span class="form-check-label">Tampilkan</span></label>
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Deskripsi</b>
		</div>
		<div class="col-sm-6 col-lg">
			<textarea class="form-control" name="description" rows="5" placeholder="Deskripsi">{{ category.description }}</textarea>
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Meta Title</b>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="meta_title" value="{{ category.metaTitle }}" placeholder="Meta Title">
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Meta Desc</b>
		</div>
		<div class="col-sm-6 col-lg">
			<textarea class="form-control" name="meta_desc" rows="2" placeholder="Meta Desc">{{ category.metaDesc }}</textarea>
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			<b>Meta Keyword</b>
		</div>
		<div class="col-sm-6 col-lg">
			<input class="form-control" type="text" name="meta_keyword" value="{{ category.metaKeyword }}" placeholder="Meta Desc">
		</div>
	</div>
	<div class="row g-2 align-items-end mb-3">
		<div class="col-sm-6 col-lg">
			&nbsp;
		</div>
		<div class="col-sm-6 col-lg">
			<button type="submit" class="btn btn-primary">SIMPAN</button>
		</div>
	</div>
</form>
